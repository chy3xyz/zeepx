package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	tea "charm.land/bubbletea/v2"
	"zeepx/tools"
)

// === Anthropic Messages API types ===

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	Stream    bool               `json:"stream"`
	System    string             `json:"system,omitempty"`
	Messages  []anthropicMessage `json:"messages"`
	Tools     []anthropicTool    `json:"tools,omitempty"`
}

type anthropicMessage struct {
	Role    string             `json:"role"`    // "user" or "assistant"
	Content []anthropicContent `json:"content"` // array of content blocks
}

type anthropicContent struct {
	Type   string          `json:"type"`
	Text   string          `json:"text,omitempty"`    // "text" block
	Name   string          `json:"name,omitempty"`    // "tool_use"
	Input  json.RawMessage `json:"input,omitempty"`   // "tool_use"
	ID     string          `json:"id,omitempty"`      // "tool_use"
	Source *imageSource    `json:"source,omitempty"`  // "image" block

	// tool_result fields
	ToolUseID string `json:"tool_use_id,omitempty"` // "tool_result"
	Content   string `json:"content,omitempty"`     // "tool_result" (string)
	IsError   bool   `json:"is_error,omitempty"`    // "tool_result"
}

type imageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

type anthropicTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema anthropicSchema `json:"input_schema"`
}

type anthropicSchema struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties,omitempty"`
	Required   []string               `json:"required,omitempty"`
}

// === Conversion functions ===

// convertToAnthropicMessages converts internal ChatMessage format to Anthropic format.
// Returns the system prompt string (separate top-level field in Anthropic) and the message list.
func convertToAnthropicMessages(convo []ChatMessage) (string, []anthropicMessage) {
	systemPrompt := ""

	// Extract system message for top-level system field
	for _, m := range convo {
		if m.Role == "system" {
			systemPrompt = m.Content
			break
		}
	}

	var msgs []anthropicMessage
	for _, m := range convo {
		if m.Role == "system" {
			continue // handled as top-level system
		}

		am := anthropicMessage{Role: m.Role}

		switch m.Role {
		case "user":
			if len(m.ContentParts) > 0 {
				for _, cp := range m.ContentParts {
					switch cp.Type {
					case "text":
						am.Content = append(am.Content, anthropicContent{Type: "text", Text: cp.Text})
					case "image_url":
						if cp.ImageURL != nil {
							mediaType, data, ok := parseDataURL(cp.ImageURL.URL)
							if ok {
								am.Content = append(am.Content, anthropicContent{
									Type: "image",
									Source: &imageSource{
										Type:      "base64",
										MediaType: mediaType,
										Data:      data,
									},
								})
							}
						}
					}
				}
			} else if m.Content != "" {
				am.Content = append(am.Content, anthropicContent{Type: "text", Text: m.Content})
			}

		case "assistant":
			// Text content
			if m.Content != "" {
				am.Content = append(am.Content, anthropicContent{Type: "text", Text: m.Content})
			}
			// Tool calls as tool_use blocks
			for _, tc := range m.ToolCalls {
				var input json.RawMessage
				if tc.Function.Arguments != "" {
					input = json.RawMessage(tc.Function.Arguments)
				} else {
					input = json.RawMessage("{}")
				}
				am.Content = append(am.Content, anthropicContent{
					Type:  "tool_use",
					ID:    tc.ID,
					Name:  tc.Function.Name,
					Input: input,
				})
			}

		case "tool":
			// Tool results: Anthropic requires role="user" with tool_result content blocks
			am.Role = "user"
			am.Content = append(am.Content, anthropicContent{
				Type:      "tool_result",
				ToolUseID: m.ToolCallID,
				Content:   m.Content,
			})
		}

		if len(am.Content) > 0 {
			msgs = append(msgs, am)
		}
	}

	return systemPrompt, msgs
}

// parseDataURL extracts media type and base64 data from a data URL.
// Returns mediaType, data, and whether parsing succeeded.
func parseDataURL(url string) (string, string, bool) {
	const prefix = "data:"
	if !strings.HasPrefix(url, prefix) {
		return "", "", false
	}
	rest := url[len(prefix):]
	commaIdx := strings.IndexByte(rest, ',')
	if commaIdx < 0 {
		return "", "", false
	}
	mediaType := rest[:commaIdx]
	// Strip parameters like ;base64
	if semiIdx := strings.IndexByte(mediaType, ';'); semiIdx >= 0 {
		mediaType = mediaType[:semiIdx]
	}
	data := rest[commaIdx+1:]
	return mediaType, data, true
}

// convertToAnthropicTools converts OpenAI-format tool specs to Anthropic format.
func convertToAnthropicTools(specs []tools.OpenAIToolSpec) []anthropicTool {
	if len(specs) == 0 {
		return nil
	}
	out := make([]anthropicTool, 0, len(specs))
	for _, s := range specs {
		schema := anthropicSchema{
			Type:       s.Function.Parameters.Type,
			Required:   s.Function.Parameters.Required,
		}
		if s.Function.Parameters.Properties != nil {
			schema.Properties = make(map[string]interface{}, len(s.Function.Parameters.Properties))
			for k, v := range s.Function.Parameters.Properties {
				prop := map[string]interface{}{
					"type":        v.Type,
					"description": v.Description,
				}
				// Only add optional fields if they are set
				if len(v.Enum) > 0 {
					prop["enum"] = v.Enum
				}
				if v.Items != nil {
					prop["items"] = v.Items
				}
				if v.MinItems != nil {
					prop["minItems"] = *v.MinItems
				}
				if v.MaxItems != nil {
					prop["maxItems"] = *v.MaxItems
				}
				schema.Properties[k] = prop
			}
		}
		out = append(out, anthropicTool{
			Name:        s.Function.Name,
			Description: s.Function.Description,
			InputSchema: schema,
		})
	}
	return out
}

// === Anthropic SSE event ===

type anthropicSSEEvent struct {
	Type         string              `json:"type"`
	Delta        *anthropicDelta     `json:"delta,omitempty"`
	ContentBlock *anthropicBlockInfo `json:"content_block,omitempty"`
	Index        *int                `json:"index,omitempty"`
	Usage        *UsageInfo          `json:"usage,omitempty"`
	Message      *struct {
		Usage *UsageInfo `json:"usage,omitempty"`
	} `json:"message,omitempty"`
}

type anthropicDelta struct {
	Type        string `json:"type"`
	Text        string `json:"text,omitempty"`
	Thinking    string `json:"thinking,omitempty"`
	PartialJSON string `json:"partial_json,omitempty"`
}

type anthropicBlockInfo struct {
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// streamOnceAnthropic is the Anthropic Messages API equivalent of streamOnce.
func streamOnceAnthropic(
	ctx context.Context,
	apiKey, baseURL, modelID string,
	convo []ChatMessage,
	maxTokens int,
	toolSpecs []tools.OpenAIToolSpec,
	ch chan<- tea.Msg,
) (string, string, []ToolCall, *UsageInfo, error) {

	systemPrompt, messages := convertToAnthropicMessages(convo)
	antTools := convertToAnthropicTools(toolSpecs)

	// Strip trailing /v1 from baseURL (user may configure baseURL as API root)
	baseURL = strings.TrimSuffix(baseURL, "/v1")

	body, err := json.Marshal(anthropicRequest{
		Model:     modelID,
		MaxTokens: maxTokens,
		Stream:    true,
		System:    systemPrompt,
		Messages:  messages,
		Tools:     antTools,
	})
	if err != nil {
		return "", "", nil, nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", "", nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		return "", "", nil, nil, fmt.Errorf("Anthropic HTTP %d: %s", resp.StatusCode, string(b))
	}

	var (
		contentBuilder  strings.Builder
		reasoningBuilder strings.Builder
		currentToolID   string
		currentToolName string
		toolArgsBuilder strings.Builder
		toolCallsList   []ToolCall
		lastUsage       *UsageInfo
	)

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		dataStr := strings.TrimPrefix(line, "data: ")

		var event anthropicSSEEvent
		if err := json.Unmarshal([]byte(dataStr), &event); err != nil {
			continue
		}

		switch event.Type {
		case "message_start":
			if event.Message != nil && event.Message.Usage != nil {
				lastUsage = event.Message.Usage
			}

		case "content_block_start":
			if event.ContentBlock != nil {
				switch event.ContentBlock.Type {
				case "text":
					// Text block starting — nothing to track
				case "tool_use":
					currentToolID = event.ContentBlock.ID
					currentToolName = event.ContentBlock.Name
					toolArgsBuilder.Reset()
				}
			}

		case "content_block_delta":
			if event.Delta != nil {
				switch event.Delta.Type {
				case "text_delta":
					contentBuilder.WriteString(event.Delta.Text)
					ch <- TokenMsg(event.Delta.Text)
				case "input_json_delta":
					if event.Delta.PartialJSON != "" {
						toolArgsBuilder.WriteString(event.Delta.PartialJSON)
					}
				case "thinking_delta":
					reasoningBuilder.WriteString(event.Delta.Thinking)
					ch <- ReasoningTokenMsg(event.Delta.Thinking)
				}
			}

		case "content_block_stop":
			if currentToolID != "" {
				toolCallsList = append(toolCallsList, ToolCall{
					ID:   currentToolID,
					Type: "function",
					Function: ToolCallFunc{
						Name:      currentToolName,
						Arguments: toolArgsBuilder.String(),
					},
				})
				currentToolID = ""
				currentToolName = ""
			}

		case "message_delta":
			if event.Usage != nil {
				lastUsage = event.Usage
			}

		case "message_stop":
			// Stream complete

		case "ping":
			// Keep-alive, ignore
		}
	}

	if err := scanner.Err(); err != nil {
		return contentBuilder.String(), reasoningBuilder.String(), toolCallsList, lastUsage, err
	}

	return contentBuilder.String(), reasoningBuilder.String(), toolCallsList, lastUsage, nil
}
