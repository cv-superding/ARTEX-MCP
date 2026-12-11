package main

// 运维侧六组：技能与工具库、agent、外部接入、报告、对话、设置。

func skillGroup() *tgroup {
	return newGroup("artex_skills",
		"技能与工具库：技能增删改查、文件读写、可见性、工具开关",
		map[string]act{
			"list":              {method: "GET", path: "/api/skills", desc: "技能列表"},
			"create":            {method: "POST", path: "/api/skills", body: true, desc: "新建技能"},
			"missing":           {method: "GET", path: "/api/skills/missing", desc: "依赖缺失的技能"},
			"usage":             {method: "GET", path: "/api/skills/{name}/usage", desc: "技能使用统计"},
			"meta":              {method: "PUT", path: "/api/skills/{name}/meta", body: true, desc: "改技能元信息"},
			"dirs":              {method: "POST", path: "/api/skills/{name}/dirs", body: true, desc: "建子目录"},
			"files":             {method: "GET", path: "/api/skills/{name}/files", desc: "列技能内文件"},
			"file":              {method: "GET", path: "/api/skills/{name}/files/{path}", desc: "读技能内文件（path 可含 /）"},
			"file_put":          {method: "PUT", path: "/api/skills/{name}/files/{path}", body: true, desc: "写技能内文件，data 含 content"},
			"file_del":          {method: "DELETE", path: "/api/skills/{name}/files/{path}", danger: true, desc: "删技能内文件"},
			"del":               {method: "DELETE", path: "/api/skills/{name}", danger: true, desc: "删技能"},
			"visibility":        {method: "GET", path: "/api/visibility/skill/{name}", desc: "技能可见性"},
			"visibility_toggle": {method: "POST", path: "/api/visibility/skill/toggle", body: true, desc: "切换技能可见性"},
			"visibility_any":    {method: "GET", path: "/api/visibility/{kind}/{id}", desc: "任意对象可见性（kind 如 skill/agent/tool）"},
			"visibility_toggle_any": {method: "POST", path: "/api/visibility/toggle", body: true, desc: "切换任意对象可见性（data 含 kind/id）"},
			"tools":             {method: "GET", path: "/api/tools", desc: "工具库与状态"},
			"tool_update":       {method: "PUT", path: "/api/tools/{key}", body: true, desc: "改工具配置"},
			"tool_custom":       {method: "POST", path: "/api/tools/custom", body: true, desc: "新增自定义工具"},
			"tool_test":         {method: "POST", path: "/api/tools/custom/test", body: true, desc: "测试自定义工具"},
			"tool_reset":        {method: "POST", path: "/api/tools/{key}/reset", desc: "重置工具"},
		},
		[]string{"list", "create", "files", "file", "file_put", "meta", "usage", "tools", "tool_update", "tool_custom"})
}

func agentGroup() *tgroup {
	return newGroup("artex_agents",
		"agent 编排：prompt、变量、配置、可见性、触发条件、收尾",
		map[string]act{
			"list":            {method: "GET", path: "/api/agents", desc: "agent 列表"},
			"get":             {method: "GET", path: "/api/agents/{key}", desc: "agent 详情"},
			"create":          {method: "POST", path: "/api/agents", body: true, desc: "新建 agent"},
			"update":          {method: "PATCH", path: "/api/agents/{key}", body: true, desc: "改 agent 元信息"},
			"del":             {method: "DELETE", path: "/api/agents/{key}", danger: true, desc: "删 agent"},
			"config":          {method: "PUT", path: "/api/agents/{key}/config", body: true, desc: "改配置（模型/开关）"},
			"prompt_list":     {method: "GET", path: "/api/agents/{key}/prompts", desc: "该 agent 的提示词片段"},
			"prompt_put":      {method: "PUT", path: "/api/agents/{key}/prompt", body: true, desc: "改提示词"},
			"prompt_reset":    {method: "POST", path: "/api/agents/{key}/prompt/reset", desc: "恢复默认提示词"},
			"prompt_preview":  {method: "POST", path: "/api/agents/{key}/prompt/preview", body: true, desc: "预览渲染后的提示词"},
			"variables":       {method: "GET", path: "/api/agents/{key}/variables", desc: "模板变量"},
			"wrapup":          {method: "PUT", path: "/api/agents/{key}/wrapup", body: true, desc: "收尾配置"},
			"wrapup_reset":    {method: "POST", path: "/api/agents/{key}/wrapup/reset", desc: "恢复默认收尾"},
			"triggers":        {method: "GET", path: "/api/agents/{key}/triggers", desc: "触发条件"},
			"trigger_add":     {method: "POST", path: "/api/agents/{key}/triggers", body: true, desc: "加触发条件"},
			"trigger_patch":   {method: "PATCH", path: "/api/triggers/{id}", body: true, desc: "改触发条件"},
			"trigger_del":     {method: "DELETE", path: "/api/triggers/{id}", danger: true, desc: "删触发条件"},
			"visibility":      {method: "GET", path: "/api/agents/{key}/visibility", desc: "可见性"},
			"visibility_put":  {method: "PUT", path: "/api/agents/{key}/visibility", body: true, desc: "改可见性"},
		},
		[]string{"list", "get", "config", "prompt_list", "prompt_put", "prompt_preview", "variables", "triggers", "visibility"})
}

func integrationGroup() *tgroup {
	return newGroup("artex_integrations",
		"外部接入：MCP 服务器、ScopeSentry 同步、实验室桥",
		map[string]act{
			"mcp_list":       {method: "GET", path: "/api/mcp", desc: "已配置的 MCP 服务器"},
			"mcp_add":        {method: "POST", path: "/api/mcp", body: true, desc: "新增 MCP 服务器"},
			"mcp_del":        {method: "DELETE", path: "/api/mcp/{id}", danger: true, desc: "删 MCP 服务器"},
			"mcp_tools":      {method: "GET", path: "/api/mcp/{id}/tools", desc: "该服务器的工具清单"},
			"mcp_refresh":    {method: "POST", path: "/api/mcp/{id}/refresh", desc: "刷新工具清单"},
			"sync_status":    {method: "GET", path: "/api/sync/scopesentry/status", desc: "ScopeSentry 同步状态"},
			"sync_datasource": {method: "POST", path: "/api/sync/scopesentry/datasource", body: true, desc: "设置数据源"},
			"sync_projects":  {method: "GET", path: "/api/sync/scopesentry/projects", desc: "远端项目"},
			"sync_tasks":     {method: "GET", path: "/api/sync/scopesentry/tasks", desc: "远端任务"},
			"sync_run":       {method: "POST", path: "/api/sync/scopesentry/sync", body: true, desc: "触发同步"},
			"bridges":        {method: "GET", path: "/api/lab/bridges", desc: "实验室桥列表"},
			"bridge_add":     {method: "POST", path: "/api/lab/bridges", body: true, desc: "加桥"},
			"bridge_del":     {method: "DELETE", path: "/api/lab/bridges", body: true, danger: true, desc: "删桥"},
		},
		[]string{"mcp_list", "mcp_add", "mcp_tools", "sync_status", "sync_projects", "sync_run", "bridges"})
}

func reportGroup() *tgroup {
	return newGroup("artex_report",
		"交付：报告导出（md/csv）、发现清单导出、存储报表",
		map[string]act{
			"report":          {method: "GET", path: "/api/report", query: []string{"format", "task_id"}, desc: "导出报告（format=md|csv）"},
			"findings_export": {method: "GET", path: "/api/exploration/findings/export", query: []string{"task_id", "format"}, desc: "导出发现清单"},
			"storage":         {method: "GET", path: "/api/storage", desc: "存储报表"},
		},
		[]string{"report", "findings_export", "storage"})
}

func chatGroup() *tgroup {
	return newGroup("artex_chat",
		"对话：给任务/会话发消息，查消息历史",
		map[string]act{
			"send":          {method: "POST", path: "/api/chat", body: true, desc: "发消息（data 含 task_id/content）"},
			"status":        {method: "GET", path: "/api/tasks/{id}/chat/status", desc: "该任务对话状态"},
			"stop":          {method: "POST", path: "/api/tasks/{id}/chat/stop", desc: "停止对话"},
			"mentions":      {method: "GET", path: "/api/chat/mentions", desc: "@ 提及候选"},
			"conversations": {method: "GET", path: "/api/conversations", query: []string{"limit", "offset"}, desc: "会话列表"},
			"conv_create":   {method: "POST", path: "/api/conversations", body: true, desc: "新建会话"},
			"conv_messages": {method: "GET", path: "/api/conversations/{id}/messages", query: []string{"limit"}, desc: "会话消息"},
			"conv_send":     {method: "POST", path: "/api/conversations/{id}/messages", body: true, desc: "往会话发消息"},
			"conv_stop":     {method: "POST", path: "/api/conversations/{id}/stop", desc: "停止会话生成"},
			"conv_del":      {method: "DELETE", path: "/api/conversations/{id}", danger: true, desc: "删会话"},
		},
		[]string{"send", "status", "stop", "conversations", "conv_messages", "conv_send"})
}

func settingsGroup() *tgroup {
	return newGroup("artex_settings",
		"设置：全局配置、LLM 与档案、代理池、通知、NAS、工作区、用量记录",
		map[string]act{
			"get":              {method: "GET", path: "/api/settings", desc: "全局设置"},
			"put":              {method: "PUT", path: "/api/settings", body: true, desc: "改全局设置（先 get 再改）"},
			"llm":              {method: "GET", path: "/api/llm", desc: "LLM 配置"},
			"llm_put":          {method: "POST", path: "/api/llm", body: true, desc: "改 LLM 配置"},
			"llm_test":         {method: "POST", path: "/api/llm/test", body: true, desc: "测试连通"},
			"llm_profiles":     {method: "GET", path: "/api/llm/profiles", desc: "模型档案列表"},
			"llm_profile_add":  {method: "POST", path: "/api/llm/profiles", body: true, desc: "新增档案"},
			"llm_profile_del":  {method: "DELETE", path: "/api/llm/profiles/{id}", danger: true, desc: "删档案"},
			"llm_active":       {method: "POST", path: "/api/llm/profiles/active", body: true, desc: "切换生效档案"},
			"llm_pool":         {method: "GET", path: "/api/llm/pool", desc: "连接池状态"},
			"llm_pool_reset":   {method: "POST", path: "/api/llm/pool/reset", desc: "重置连接池"},
			"llm_retry":        {method: "GET", path: "/api/llm/retry-policy", desc: "重试策略"},
			"llm_retry_put":    {method: "POST", path: "/api/llm/retry-policy", body: true, desc: "改重试策略"},
			"llm_records":      {method: "GET", path: "/api/llm/records", query: []string{"limit", "offset"}, desc: "LLM 调用记录"},
			"llm_record":       {method: "GET", path: "/api/llm/records/{id}", desc: "单条调用记录"},
			"llm_records_del":  {method: "DELETE", path: "/api/llm/records", danger: true, desc: "清空调用记录"},
			"llm_models":       {method: "POST", path: "/api/llm/models", body: true, desc: "拉取供应商可用模型列表（OpenAI/Anthropic 格式，可回退档案存的 key）"},
			"llm_strix_profile": {method: "POST", path: "/api/llm/profiles/strix", body: true, desc: "设置 Strix 使用的 LLM 档案"},
			"llm_record_tasks": {method: "GET", path: "/api/llm/records/tasks", desc: "按任务的调用记录"},
			"llm_record_models": {method: "GET", path: "/api/llm/records/by-model", desc: "按模型的调用记录"},
			"strix":            {method: "GET", path: "/api/strix", desc: "Strix 配置"},
			"strix_put":        {method: "PUT", path: "/api/strix", body: true, desc: "改 Strix 配置"},
			"strix_test":       {method: "POST", path: "/api/strix/test", body: true, desc: "测试 Strix"},
			"strix_runs":       {method: "GET", path: "/api/strix/runs", desc: "Strix 运行记录"},
			"strix_run":        {method: "GET", path: "/api/strix/runs/{name}", desc: "单个 Strix 运行详情"},
			"proxy_pool":       {method: "GET", path: "/api/proxy-pool", desc: "代理池"},
			"proxy_pool_put":   {method: "PUT", path: "/api/proxy-pool", body: true, desc: "改代理池"},
			"proxy_check":      {method: "POST", path: "/api/proxy-pool/check", body: true, desc: "检测代理可用性"},
			"notify_meta":      {method: "GET", path: "/api/notify/meta", desc: "通知渠道元信息"},
			"notify_channels":  {method: "GET", path: "/api/notify/channels", desc: "通知渠道"},
			"notify_add":       {method: "POST", path: "/api/notify/channels", body: true, desc: "新增通知渠道"},
			"notify_patch":     {method: "PATCH", path: "/api/notify/channels/{id}", body: true, desc: "改通知渠道"},
			"notify_del":       {method: "DELETE", path: "/api/notify/channels/{id}", danger: true, desc: "删通知渠道"},
			"notify_test":      {method: "POST", path: "/api/notify/channels/{id}/test", desc: "测试通知渠道"},
			"notify_deliveries": {method: "GET", path: "/api/notify/deliveries", query: []string{"limit"}, desc: "通知投递记录"},
			"nas_config":       {method: "GET", path: "/api/nas/config", desc: "NAS 配置"},
			"nas_config_put":   {method: "PUT", path: "/api/nas/config", body: true, desc: "改 NAS 配置"},
			"nas_test":         {method: "POST", path: "/api/nas/test", body: true, desc: "测试 NAS"},
			"nas_stats":        {method: "GET", path: "/api/nas/stats", desc: "NAS 统计"},
			"workspace_list":   {method: "GET", path: "/api/workspace/list", query: []string{"path"}, desc: "列工作区目录"},
			"workspace_read":   {method: "GET", path: "/api/workspace/read", query: []string{"path"}, desc: "读工作区文件"},
			"workspace_write":  {method: "POST", path: "/api/workspace/write", body: true, desc: "写工作区文件"},
			"workspace_mkdir":  {method: "POST", path: "/api/workspace/mkdir", body: true, desc: "建目录"},
			"workspace_del":    {method: "DELETE", path: "/api/workspace/delete", query: []string{"path"}, danger: true, desc: "删工作区文件"},
		},
		[]string{"get", "put", "llm", "llm_profiles", "llm_active", "strix", "proxy_pool", "notify_channels", "workspace_list", "workspace_read"})
}
