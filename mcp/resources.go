package mcp

import (
	"encoding/json"
	"strings"
)

// MCPResource is a resource exposed by an MCP server.
type MCPResource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
}

// ListResourcesResult is the response to resources/list.
type ListResourcesResult struct {
	Resources []MCPResource `json:"resources"`
}

// ReadResourceParams is the params for resources/read.
type ReadResourceParams struct {
	URI string `json:"uri"`
}

// ReadResourceResult is the response to resources/read.
type ReadResourceResult struct {
	Contents []ResourceContent `json:"contents"`
}

// ResourceContent is a content item in a resource.
type ResourceContent struct {
	URI      string `json:"uri"`
	MimeType string `json:"mimeType,omitempty"`
	Text     string `json:"text,omitempty"`
	Blob     string `json:"blob,omitempty"`
}

// ListResources lists all resources from the server.
func (c *Client) ListResources() ([]MCPResource, error) {
	raw, err := c.t.call("resources/list", map[string]any{})
	if err != nil {
		return nil, err
	}
	var out ListResourcesResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out.Resources, nil
}

// ReadResource reads a specific resource by URI.
func (c *Client) ReadResource(uri string) (*ReadResourceResult, error) {
	params := ReadResourceParams{URI: uri}
	raw, err := c.t.call("resources/read", params)
	if err != nil {
		return nil, err
	}
	var out ReadResourceResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// formatResourceListCompact builds a short summary of available resources for
// the tool description displayed to the LLM.
func formatResourceListCompact(resources []MCPResource) string {
	if len(resources) == 0 {
		return ""
	}
	var sb strings.Builder
	for i, r := range resources {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(r.URI)
		if r.Name != "" && r.Name != r.URI {
			sb.WriteString(" (")
			sb.WriteString(r.Name)
			sb.WriteString(")")
		}
	}
	return sb.String()
}
