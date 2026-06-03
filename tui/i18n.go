package tui

import (
	"sync/atomic"
)

// Lang 是支持的语言枚举。当前只有中英两档。
type Lang string

const (
	LangZH Lang = "zh"
	LangEN Lang = "en"
)

// currentLang 是进程当前语言。atomic.Value 允许 /lang 切换时无锁读写,
// View() 渲染线程跟 Update() 修改线程读到的值各自一致。
var currentLang atomic.Value

func init() {
	currentLang.Store(loadLangFromDisk())
}

// CurrentLang 返回当前语言。
func CurrentLang() Lang {
	if v, ok := currentLang.Load().(Lang); ok {
		return v
	}
	return LangZH
}

// SetLang 切换语言并持久化到 ~/.zeepx/meta.json。
// 失败(权限/磁盘满)不致命,只是下次启动回退到默认中文。
func SetLang(l Lang) {
	if l != LangEN {
		l = LangZH
	}
	currentLang.Store(l)
	metaUpdate(func(m *meta) { m.Lang = string(l) })
}

// T 按当前语言查表,key 找不到回退 key 本身(方便开发期定位漏译)。
func T(key string) string {
	l := CurrentLang()
	if bundle, ok := translations[key]; ok {
		if v, ok := bundle[l]; ok && v != "" {
			return v
		}
		// 缺当前语言的翻译时,回退中文(默认全集)
		if v, ok := bundle[LangZH]; ok {
			return v
		}
	}
	return key
}

// loadLangFromDisk 从 ~/.zeepx/meta.json 读语言。没设置 / 不识别回退中文。
func loadLangFromDisk() Lang {
	if Lang(metaGet().Lang) == LangEN {
		return LangEN
	}
	return LangZH
}

// translations 是所有 UI 字符串的多语言映射。key 用 dotted-namespace 风格,方便分组管理。
// 新增 key 时记得每个语言都填,缺译会回退中文(开发期没问题,生产可见时显得不专业)。
var translations = map[string]map[Lang]string{
	// === Slash 命令描述 ===
	"cmd.plan.desc": {
		LangZH: "切到只读模式",
		LangEN: "Switch to read-only mode",
	},
	"cmd.auto.desc": {
		LangZH: "切回全工具模式",
		LangEN: "Switch back to full-tools mode",
	},
	"cmd.review.desc": {
		LangZH: "切到审核模式",
		LangEN: "Switch to review mode",
	},
	"cmd.mode.desc": {
		LangZH: "显示当前模式",
		LangEN: "Show current mode",
	},
	"cmd.config.desc": {
		LangZH: "重新配置 API key",
		LangEN: "Reconfigure API key",
	},
	"cmd.skills.desc": {
		LangZH: "列出可用 skill",
		LangEN: "List available skills",
	},
	"cmd.mcp-list.desc": {
		LangZH: "列出 MCP server 及状态",
		LangEN: "List MCP servers & status",
	},
	"cmd.mcp-add.desc": {
		LangZH: "添加 MCP server（弹窗）",
		LangEN: "Add an MCP server (popup)",
	},
	"cmd.mcp-delete.desc": {
		LangZH: "删除 MCP server（弹窗）",
		LangEN: "Delete an MCP server (popup)",
	},
	"cmd.evolve.desc": {
		LangZH: "手动触发进化（提取本轮模式为候选 skill）",
		LangEN: "Manually trigger evolution (extract patterns as candidate skill)",
	},
	"cmd.evolve-review.desc": {
		LangZH: "审核进化候选 skill（弹窗）",
		LangEN: "Review evolution skill drafts (popup)",
	},
	"evolve.no_drafts": {
		LangZH: "暂无待审核的进化候选",
		LangEN: "No pending evolution drafts",
	},
	"evolve.view_hint": {
		LangZH: "Enter 查看  a 批准  d 拒绝  q 退出",
		LangEN: "Enter view  a approve  d reject  q quit",
	},
	"evolve.saved": {
		LangZH: "已保存候选 skill: %s (%s)",
		LangEN: "Saved candidate skill: %s (%s)",
	},
	"evolve.approved": {
		LangZH: "已批准: %s (%s)",
		LangEN: "Approved: %s (%s)",
	},
	"evolve.rejected": {
		LangZH: "已拒绝: %s",
		LangEN: "Rejected: %s",
	},
	"evolve.no_snapshot": {
		LangZH: "当前轮次无可提取的快照，请先进行一次包含工具调用的对话",
		LangEN: "No snapshot for current turn, run a conversation with tool calls first",
	},
	"evolve.analyzing": {
		LangZH: "正在分析本轮对话提取模式…查看结果: /evolve-review",
		LangEN: "Analyzing current session for patterns… review: /evolve-review",
	},
	"cmd.provider.desc": {
		LangZH: "配置多供应商 API key（弹窗）",
		LangEN: "Configure provider API keys (popup)",
	},
	"cmd.switch.desc": {
		LangZH: "循环切换到下一个供应商",
		LangEN: "Cycle to next provider",
	},
	"cmd.lang.desc": {
		LangZH: "切换语言 / Switch language",
		LangEN: "Switch language / 切换语言",
	},
	"cmd.init.desc": {
		LangZH: "分析项目并生成 CLAUDE.md",
		LangEN: "Analyze project and generate CLAUDE.md",
	},
	"cmd.clear.desc": {
		LangZH: "清空当前会话",
		LangEN: "Clear current session",
	},
	"cmd.apply.desc": {
		LangZH: "应用最近一次 Write/Update 结果到文件",
		LangEN: "Apply the most recent Write/Update result to file",
	},
	"clear.done": {
		LangZH: "会话已清空",
		LangEN: "Session cleared",
	},
	"cmd.compact.desc": {
		LangZH: "手动压缩会话历史(保留 20%)",
		LangEN: "Manually compact session history (keep 20%)",
	},
	"cmd.cost.desc": {
		LangZH: "显示 token 费用统计",
		LangEN: "Show token cost statistics",
	},
	"cmd.stats.desc": {
		LangZH: "显示会话统计",
		LangEN: "Show session statistics",
	},
	"cmd.doctor.desc": {
		LangZH: "诊断配置和连接状态",
		LangEN: "Diagnose configuration and connectivity",
	},
	"cmd.search.desc": {
		LangZH: "搜索聊天历史",
		LangEN: "Search chat history",
	},
	"cmd.help.desc": {
		LangZH: "帮助",
		LangEN: "Help",
	},

	// === /search 输出 ===
	"search.usage": {
		LangZH: "用法: /search <关键词>",
		LangEN: "Usage: /search <keyword>",
	},
	"search.not_found": {
		LangZH: "未找到: %s",
		LangEN: "Not found: %s",
	},

	// === /help 输出 ===
	"help.body": {
		LangZH: "\n**Slash 命令**\n\n" +
			"- `/plan` — 切到只读模式(仅 Read / List / Grep / Glob / Tree / Search / Fetch / Memory)\n" +
			"- `/auto` — 切回全工具模式(默认)\n" +
			"- `/review` — 切到审核模式(Write/Update/Bash 需人工确认)\n" +
			"- `/mode` — 显示当前模式\n" +
			"- `/config` — 重新配置 API key (覆盖 `~/.zeepx/model.yaml`)\n" +
				"- `/provider` — 配置供应商 API key（弹窗）\n" +
				"- `/switch` — 循环切换到下一个供应商\n" +
			"- `/skills` — 列出可用 skill\n" +
			"- `/mcp-list` `/mcp-add` `/mcp-delete` — 管理 MCP server\n" +
			"- `/search` — 搜索聊天历史\n" +
				"- `/lang` — 切换语言 (中/英)\n" +
			"- `/clear` — 清空当前会话\n" +
				"- `/init` — 分析项目并生成 CLAUDE.md\n" +
			"- `/compact` — 手动压缩会话历史(保留尾部 20%)\n" +
			"- `/cost` — 显示 token 费用统计\n" +
			"- `/stats` — 显示会话统计\n" +
			"- `/apply` — 应用最近一次 Write/Update 结果到文件\n" +
			"- `/help` — 帮助\n\n" +
			"**快捷键**\n\n" +
			"- `Enter` — 发送\n" +
			"- `Ctrl+Shift+A` / macOS `Cmd+Shift+A` — 输入框全选\n" +
			"- `Ctrl+V` — 粘贴(含图片)\n" +
			"- `Ctrl+O` — 打开选中的文件路径\n" +
			"- `Esc` — 中断当前对话\n" +
			"- `Ctrl+C` — 退出程序",
		LangEN: "\n**Slash commands**\n\n" +
			"- `/plan` — Switch to read-only mode (Read / List / Grep / Glob / Tree / Search / Fetch / Memory only)\n" +
			"- `/auto` — Switch back to full-tools mode (default)\n" +
			"- `/review` — Switch to review mode (Write/Update/Bash require confirmation)\n" +
			"- `/mode` — Show current mode\n" +
			"- `/config` — Reconfigure API key (overwrites `~/.zeepx/model.yaml`)\n" +
				"- `/provider` — Configure provider API keys (popup)\n" +
				"- `/switch` — Cycle to next provider\n" +
			"- `/skills` — List available skills\n" +
			"- `/mcp-list` `/mcp-add` `/mcp-delete` — Manage MCP servers\n" +
			"- `/search` — Search chat history\n" +
				"- `/lang` — Switch language (zh/en)\n" +
			"- `/clear` — Clear current session\n" +
				"- `/init` — Analyze project and generate CLAUDE.md\n" +
			"- `/compact` — Manually compact session history (keep last 20%)\n" +
			"- `/cost` — Show token cost statistics\n" +
			"- `/stats` — Show session statistics\n" +
			"- `/apply` — Apply the most recent Write/Update result to file\n" +
			"- `/help` — Help\n\n" +
			"**Keybindings**\n\n" +
			"- `Enter` — Send\n" +
			"- `Ctrl+Shift+A` / macOS `Cmd+Shift+A` — Select all in input\n" +
			"- `Ctrl+V` — Paste (including images)\n" +
			"- `Ctrl+O` — Open selected file path\n" +
			"- `Esc` — Interrupt current turn\n" +
			"- `Ctrl+C` — Quit",
	},

	// === 模式提示 ===
	"mode.plan":   {LangZH: "plan", LangEN: "plan"},
	"mode.auto":   {LangZH: "auto", LangEN: "auto"},
	"mode.review": {LangZH: "review", LangEN: "review"},
	"mode.current_prefix": {
		LangZH: "当前模式: ",
		LangEN: "Current mode: ",
	},
	"mode.model_suffix": {
		LangZH: ", 模型: ",
		LangEN: ", model: ",
	},
	"mode.show": {
		LangZH: "当前模式: %s",
		LangEN: "Current mode: %s",
	},
	"mode.unknown_cmd": {
		LangZH: "未知命令: %s (输入 /help 查看)",
		LangEN: "Unknown command: %s (type /help for help)",
	},

	// === Right panel section titles ===
	// 注:section() 会 strings.ToUpper(title) — 对英文是大写化,对中文是 no-op,两边都能用。
	"panel.endpoint":  {LangZH: "端点", LangEN: "Endpoint"},
	"panel.provider":  {LangZH: "供应商", LangEN: "Provider"},
	"panel.workspace": {LangZH: "工作区", LangEN: "Workspace"},
	"panel.models":    {LangZH: "模型", LangEN: "Models"},
	"panel.status":    {LangZH: "状态", LangEN: "Status"},
	"panel.usage":     {LangZH: "用量", LangEN: "Usage"},
	"panel.commands":  {LangZH: "命令", LangEN: "Commands"},
	"panel.codegraph": {LangZH: "代码图谱", LangEN: "CodeGraph"},
	"panel.git":       {LangZH: "版本管理", LangEN: "Git"},
	"panel.plan":      {LangZH: "计划", LangEN: "Plan"},
	"panel.settings":  {LangZH: "项目设置", LangEN: "Settings"},

	// === Right panel labels ===
	"panel.label.flash":   {LangZH: "flash ", LangEN: "flash "},
	"panel.label.pro":     {LangZH: "pro   ", LangEN: "pro   "},
	"panel.label.status":  {LangZH: "status", LangEN: "status"},
	"panel.label.mode":    {LangZH: "mode  ", LangEN: "mode  "},
	"panel.label.prompt":  {LangZH: "prompt", LangEN: "prompt"},
	"panel.label.output":  {LangZH: "output", LangEN: "output"},
	"panel.label.cache":   {LangZH: "cache ", LangEN: "cache "},
	"panel.label.time":    {LangZH: "duration", LangEN: "duration"},
	"panel.label.cgstate": {LangZH: "状态", LangEN: "status"},
	"panel.label.cgcalls": {LangZH: "调用次数", LangEN: "calls "},

	// === Status values ===
	"status.idle":      {LangZH: "idle", LangEN: "idle"},
	"status.thinking":  {LangZH: "thinking", LangEN: "thinking"},
	"status.streaming": {LangZH: "streaming", LangEN: "streaming"},
	"status.tool":      {LangZH: "tool", LangEN: "tool"},
	"status.error":     {LangZH: "error", LangEN: "error"},

	// === 输入框上方活动行 / 完成行 ===
	// footer 状态词单独成键(不复用右栏紧凑的 status.* 英文 token),这样能给中文模式
	// 提供本地化文案。footer.* 的 key 后缀与 m.status 取值一一对应(thinking/streaming/tool)。
	"footer.interrupt": {LangZH: "Esc 中断", LangEN: "Esc to interrupt"},
	"footer.thinking":  {LangZH: "思考中", LangEN: "Thinking"},
	"footer.streaming": {LangZH: "输出中", LangEN: "Responding"},
	"footer.tool":      {LangZH: "调用工具", LangEN: "Running tool"},
	"footer.error":     {LangZH: "出错", LangEN: "Error"},
	"done.done":        {LangZH: "完成", LangEN: "Done"},
	"done.tools":       {LangZH: "次工具调用", LangEN: "tool calls"},

	// === CodeGraph 状态值 ===
	"codegraph.idle":     {LangZH: "—", LangEN: "—"},
	"codegraph.loading":  {LangZH: "加载", LangEN: "loading"},
	"codegraph.ready":    {LangZH: "就绪", LangEN: "ready"},
	"codegraph.stale":    {LangZH: "更新", LangEN: "stale"},
	"codegraph.disabled": {LangZH: "已禁用", LangEN: "disabled"},
	"codegraph.degraded": {LangZH: "降级", LangEN: "degraded"},

	// === Setup modal ===
	"setup.title": {
		LangZH: "🐋 zeepx — 配置 API Key",
		LangEN: "🐋 zeepx — Configure API Key",
	},
	"setup.hint.first_run": {
		LangZH: "看起来这是首次启动。请粘贴你的 API key。\n" +
			"配置会写入 ~/.zeepx/model.yaml(权限 0600),之后启动不再询问。\n" +
			"以后可直接编辑该文件,或在聊天中输入 /config 重开本面板。",
		LangEN: "Looks like first launch. Paste your API key below.\n" +
			"Config saves to ~/.zeepx/model.yaml (perms 0600); won't ask again.\n" +
			"Edit that file directly later, or type /config in chat to reopen.",
	},
	"setup.hint.reconfig": {
		LangZH: "修改 API key — 旧值会被覆盖。\n" +
			"提交后立即生效;Esc 取消不保存。\n" +
			"如果你只想换 base_url / model id,直接编辑 ~/.zeepx/model.yaml 重启即可。",
		LangEN: "Change API key — the old value will be overwritten.\n" +
			"Saves take effect immediately; Esc to cancel.\n" +
			"To change base_url / model id only, edit ~/.zeepx/model.yaml directly and restart.",
	},
	"setup.input_label": {LangZH: "API key:", LangEN: "API key:"},
	"setup.error.empty": {
		LangZH: "API key 不能为空",
		LangEN: "API key cannot be empty",
	},
	"setup.error.save": {
		LangZH: "保存失败: %v",
		LangEN: "Save failed: %v",
	},
	"setup.error.reload": {
		LangZH: "重新加载失败: %v",
		LangEN: "Reload failed: %v",
	},
	"setup.error.required": {
		LangZH: "需先填入 API key 才能继续 (Ctrl+C 退出 zeepx)",
		LangEN: "API key required to proceed (Ctrl+C to quit zeepx)",
	},
	"setup.footer.first_run": {
		LangZH: "Enter 保存并继续 · Ctrl+C 退出 zeepx",
		LangEN: "Enter to save and continue · Ctrl+C to quit zeepx",
	},
	"setup.footer.reconfig": {
		LangZH: "Enter 保存 · Esc 取消 · Ctrl+C 退出",
		LangEN: "Enter to save · Esc to cancel · Ctrl+C to quit",
	},
	"setup.saved_to": {
		LangZH: "✓ 已保存配置到 ",
		LangEN: "✓ Config saved to ",
	},

	// === Review modal ===
	"review.title": {
		LangZH: "⏳  Review Required",
		LangEN: "⏳  Review Required",
	},
	"review.desc_prefix": {
		LangZH: "Review ",
		LangEN: "Review ",
	},
	"review.yes": {LangZH: "  [ YES ]", LangEN: "  [ YES ]"},
	"review.no":  {LangZH: "  [ NO  ]", LangEN: "  [ NO  ]"},
	"review.footer": {
		LangZH: "↑/↓ 选择 · Enter 确认 · Esc 拒绝",
		LangEN: "↑/↓ select · Enter confirm · Esc reject",
	},

	// === Lang modal ===
	"lang.title": {
		LangZH: "🌐 选择语言 / Choose Language",
		LangEN: "🌐 Choose Language / 选择语言",
	},
	"lang.option.zh": {LangZH: "中文 (Chinese)", LangEN: "中文 (Chinese)"},
	"lang.option.en": {LangZH: "English (英文)", LangEN: "English (英文)"},
	"lang.footer": {
		LangZH: "↑/↓ 选择 · Enter 确认 · Esc 取消",
		LangEN: "↑/↓ select · Enter confirm · Esc cancel",
	},
	"lang.switched": {
		LangZH: "✓ 已切换语言: %s",
		LangEN: "✓ Language switched: %s",
	},

	// === Misc ===
	"misc.terminal_too_small": {
		LangZH: "终端太小了。",
		LangEN: "Terminal too small.",
	},
	"misc.interrupted": {
		LangZH: "\n\n_已中断_\n\n",
		LangEN: "\n\n_Interrupted_\n\n",
	},
	"misc.input_placeholder": {
		LangZH: "Type a message…  Enter 发送 · Option/Alt+Enter 换行 · Esc 中断",
		LangEN: "Type a message…  Enter to send · Option/Alt+Enter newline · Esc interrupt",
	},
	"misc.history_suffix": {
		LangZH: "_(以上为历史对话,共 %d 条)_",
		LangEN: "_(history above, %d entries)_",
	},
	"misc.skills.empty": {
		LangZH: "_(没有可用 skill)_",
		LangEN: "_(no skills available)_",
	},
	"misc.skills.list_title": {
		LangZH: "可用 skill:\n",
		LangEN: "Available skills:\n",
	},

	// === 版本升级提醒 ===
	"upgrade.available": {
		LangZH: "🎉 **新版本可用**: `v%s` → `v%s`\n```\n%s\n```",
		LangEN: "🎉 **New version available**: `v%s` → `v%s`\n```\n%s\n```",
	},

	// === 复制提示 ===
	"copy.done": {
		LangZH: "✓ 已复制",
		LangEN: "✓ Copied",
	},

	// === /init command ===
	"init.analyzing": {
		LangZH: "正在分析项目结构...",
		LangEN: "Analyzing project structure...",
	},
	"init.no_api_key": {
		LangZH: "/init 需要配置 API key（/config 或 /provider）",
		LangEN: "/init requires an API key (/config or /provider)",
	},
	"init.failed": {
		LangZH: "/init 失败: %s",
		LangEN: "/init failed: %s",
	},
	"init.write_failed": {
		LangZH: "/init 写入失败: %s",
		LangEN: "/init write failed: %s",
	},
	"init.done": {
		LangZH: "已生成 %s (%d bytes)",
		LangEN: "Generated %s (%d bytes)",
	},

	// === Web dashboard ===
	"web.ready": {
		LangZH: "🌐 **本地 Web 面板已就绪** <%s>",
		LangEN: "🌐 **Local web dashboard ready** <%s>",
	},

	// === /stats command ===
	"stats.empty": {
		LangZH: "暂无统计数据，发送一条消息后自动开始统计。",
		LangEN: "No stats yet. Send a message to start tracking automatically.",
	},
	"stats.title": {
		LangZH: "会话统计",
		LangEN: "Session Statistics",
	},
	"stats.metric": {
		LangZH: "指标",
		LangEN: "Metric",
	},
	"stats.value": {
		LangZH: "数值",
		LangEN: "Value",
	},
	"stats.duration": {
		LangZH: "会话时长",
		LangEN: "Session Duration",
	},
	"stats.turns": {
		LangZH: "对话轮次",
		LangEN: "Turns",
	},
	"stats.tool_calls": {
		LangZH: "工具调用",
		LangEN: "Tool Calls",
	},
	"stats.flash_uses": {
		LangZH: "flash 使用",
		LangEN: "Flash Uses",
	},
	"stats.pro_uses": {
		LangZH: "pro 使用",
		LangEN: "Pro Uses",
	},
	"stats.provider_switches": {
		LangZH: "Provider 切换",
		LangEN: "Provider Switches",
	},
	"stats.token_type": {
		LangZH: "Token 类型",
		LangEN: "Token Type",
	},
	"stats.count": {
		LangZH: "数量",
		LangEN: "Count",
	},
	"stats.total_tokens": {
		LangZH: "总 Token",
		LangEN: "Total Tokens",
	},
	"stats.prompt_tokens": {
		LangZH: "输入 Token",
		LangEN: "Input Tokens",
	},
	"stats.completion_tokens": {
		LangZH: "输出 Token",
		LangEN: "Output Tokens",
	},
	"stats.cache_hit": {
		LangZH: "缓存命中",
		LangEN: "Cache Hit",
	},
	"stats.cache_miss": {
		LangZH: "缓存未命中",
		LangEN: "Cache Miss",
	},
	"stats.cache_hit_rate": {
		LangZH: "缓存命中率",
		LangEN: "Cache Hit Rate",
	},
	"stats.tool": {
		LangZH: "工具",
		LangEN: "Tool",
	},
	"stats.calls": {
		LangZH: "调用次数",
		LangEN: "Calls",
	},

	// === /apply 命令 ===
	"apply.no_tool_result": {
		LangZH: "没有找到最近的 Write/Update 操作",
		LangEN: "No recent Write/Update operation found",
	},
	"apply.empty_result": {
		LangZH: "最近一次工具调用的结果为空",
		LangEN: "The most recent tool call result is empty",
	},
	"apply.no_file_path": {
		LangZH: "无法从工具参数中提取文件路径",
		LangEN: "Could not extract file path from tool arguments",
	},
	"apply.write_failed": {
		LangZH: "写入 %s 失败: %s",
		LangEN: "Write to %s failed: %s",
	},
	"apply.success": {
		LangZH: "已应用到 %s (%d bytes)",
		LangEN: "Applied to %s (%d bytes)",
	},
	"apply.editor_opening": {
		LangZH: "正在打开:",
		LangEN: "Opening:",
	},
}
