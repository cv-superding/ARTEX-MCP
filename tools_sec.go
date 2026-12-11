package main

// 安全侧四组：发现、台账、C2、VPS。

func findingGroup() *tgroup {
	return newGroup("artex_findings",
		"漏洞与发现：列表/详情/统计/分组/更新/深化/复测/导出/SRC 对接/附件",
		map[string]act{
			"list":            {method: "GET", path: "/api/exploration/findings", query: []string{"task_id", "status", "q", "limit", "offset"}, desc: "发现列表"},
			"get":             {method: "GET", path: "/api/exploration/findings/{id}", desc: "发现详情"},
			"stats":           {method: "GET", path: "/api/exploration/findings/stats", desc: "发现统计（按等级/类型）"},
			"groups":          {method: "GET", path: "/api/exploration/findings/groups", query: []string{"task_id"}, desc: "按资产/类型分组"},
			"tree":            {method: "GET", path: "/api/exploration/findings/asset-tree", query: []string{"task_id"}, desc: "发现-资产树"},
			"update":          {method: "PATCH", path: "/api/exploration/findings/{id}", body: true, desc: "改发现（等级/状态/描述）"},
			"delete":          {method: "DELETE", path: "/api/exploration/findings/{id}", danger: true, desc: "删发现"},
			"lineage":         {method: "GET", path: "/api/exploration/findings/{id}/lineage", desc: "发现血缘（来源链）"},
			"deepen":          {method: "POST", path: "/api/exploration/findings/{id}/deepen", body: true, desc: "深化验证"},
			"retests":         {method: "GET", path: "/api/exploration/findings/{id}/retests", desc: "该发现的复测记录"},
			"retests_active":  {method: "GET", path: "/api/exploration/findings/retests/active", desc: "进行中的复测"},
			"retest_add":      {method: "POST", path: "/api/exploration/findings/{id}/retests", body: true, desc: "发起复测"},
			"export":          {method: "GET", path: "/api/exploration/findings/export", query: []string{"task_id", "format"}, desc: "导出发现（md/csv）"},
			"submit_platforms": {method: "GET", path: "/api/exploration/findings/submit-platforms", desc: "可提交的平台"},
			"submit_drafts":   {method: "GET", path: "/api/exploration/findings/submit-drafts", desc: "已生成的提交草稿"},
			"submit_draft":    {method: "GET", path: "/api/exploration/findings/{id}/submit-draft", desc: "单条发现的提交草稿"},
			"src_profiles":    {method: "GET", path: "/api/exploration/findings/src-profiles", desc: "SRC 平台档案"},
			"src_profile_add": {method: "POST", path: "/api/exploration/findings/src-profiles", body: true, desc: "新增 SRC 档案"},
			"src_profile_del": {method: "DELETE", path: "/api/exploration/findings/src-profiles/{id}", danger: true, desc: "删 SRC 档案"},
			"src_parse":       {method: "POST", path: "/api/exploration/findings/src-profiles/parse", body: true, desc: "解析 SRC 评分标准文本"},
			"announcements":   {method: "GET", path: "/api/src-announcements", desc: "SRC 公告"},
			"announcement_add": {method: "POST", path: "/api/src-announcements", body: true, desc: "新增公告记录"},
			"attachments":     {method: "GET", path: "/api/exploration/findings/{id}/attachments", desc: "证据附件列表"},
			"attachment_add":  {method: "POST", path: "/api/exploration/findings/{id}/attachments", body: true, desc: "登记附件"},
			"attachment_del":  {method: "DELETE", path: "/api/exploration/findings/{id}/attachments/{aid}", danger: true, desc: "删附件"},
		},
		[]string{"list", "get", "stats", "groups", "update", "deepen", "retests", "retest_add", "export", "submit_drafts", "src_profiles", "attachments"})
}

func ledgerGroup() *tgroup {
	return newGroup("artex_ledger",
		"台账与已控节点：入口会话（webshell）、凭据、隧道、shell",
		map[string]act{
			"web_sessions":     {method: "GET", path: "/api/web-sessions", query: []string{"limit", "offset"}, desc: "入口会话台账"},
			"web_session_del":  {method: "DELETE", path: "/api/web-sessions/{id}", danger: true, desc: "删入口会话"},
			"credentials":      {method: "GET", path: "/api/credentials", query: []string{"q", "limit", "offset"}, desc: "凭据台账"},
			"credential_reuse": {method: "GET", path: "/api/credentials/reuse-plan", desc: "凭据复用计划"},
			"credential_del":   {method: "DELETE", path: "/api/credentials/{id}", danger: true, desc: "删凭据"},
			"tunnels":          {method: "GET", path: "/api/tunnels", query: []string{"limit"}, desc: "隧道台账"},
			"tunnel_probe":     {method: "POST", path: "/api/tunnels/{id}/probe", desc: "探测隧道存活"},
			"tunnel_del":       {method: "DELETE", path: "/api/tunnels/{id}", danger: true, desc: "删隧道"},
			"shells":           {method: "GET", path: "/api/shells", query: []string{"limit"}, desc: "shell 会话列表"},
			"shell_messages":   {method: "GET", path: "/api/shells/{id}/messages", query: []string{"limit"}, desc: "shell 交互历史"},
			"shell_exec":       {method: "POST", path: "/api/shells/{id}/exec", body: true, desc: `在 shell 里执行命令，data {"cmd":"id"}`},
			"shell_test":       {method: "POST", path: "/api/shells/{id}/test", desc: "测试 shell 连通"},
			"shell_register":   {method: "POST", path: "/api/shells/{id}/register-asset", body: true, desc: "把 shell 登记成资产"},
			"shell_del":        {method: "DELETE", path: "/api/shells/{id}", danger: true, desc: "删 shell 会话"},
			"shell_msgs_clear": {method: "DELETE", path: "/api/shells/{id}/messages", danger: true, desc: "清空交互历史"},
		},
		[]string{"web_sessions", "credentials", "credential_reuse", "tunnels", "tunnel_probe", "shells", "shell_exec", "shell_messages"})
}

func c2Group() *tgroup {
	return newGroup("artex_c2",
		"C2：概览、监听器、会话、任务、事件",
		map[string]act{
			"overview":        {method: "GET", path: "/api/c2/overview", desc: "C2 概览"},
			"listeners":       {method: "GET", path: "/api/c2/listeners", desc: "监听器列表"},
			"listener_create": {method: "POST", path: "/api/c2/listeners", body: true, desc: "新建监听器"},
			"listener_update": {method: "PUT", path: "/api/c2/listeners/{id}", body: true, desc: "改监听器"},
			"listener_start":  {method: "POST", path: "/api/c2/listeners/{id}/start", desc: "启动监听器"},
			"listener_stop":   {method: "POST", path: "/api/c2/listeners/{id}/stop", desc: "停止监听器"},
			"listener_payload": {method: "GET", path: "/api/c2/listeners/{id}/payload", desc: "生成/取 payload"},
			"listener_del":    {method: "DELETE", path: "/api/c2/listeners/{id}", danger: true, desc: "删监听器"},
			"sessions":        {method: "GET", path: "/api/c2/sessions", query: []string{"listener_id", "limit"}, desc: "上线会话"},
			"session_del":     {method: "DELETE", path: "/api/c2/sessions/{id}", danger: true, desc: "删会话"},
			"session_task":    {method: "POST", path: "/api/c2/sessions/{id}/tasks", body: true, desc: "给会话下任务"},
			"tasks":           {method: "GET", path: "/api/c2/tasks", query: []string{"session_id", "limit", "offset"}, desc: "C2 任务列表"},
			"task_get":        {method: "GET", path: "/api/c2/tasks/{id}", desc: "C2 任务详情"},
			"events":          {method: "GET", path: "/api/c2/events", query: []string{"limit", "offset"}, desc: "C2 事件流"},
		},
		[]string{"overview", "listeners", "listener_create", "listener_start", "listener_stop", "listener_payload", "sessions", "session_task", "tasks", "events"})
}

func vpsGroup() *tgroup {
	return newGroup("artex_vps",
		"VPS 服务器台账：列表/详情/新增/改/删/连通检查",
		map[string]act{
			"list":   {method: "GET", path: "/api/vps", desc: "VPS 列表"},
			"get":    {method: "GET", path: "/api/vps/{id}", desc: "VPS 详情"},
			"create": {method: "POST", path: "/api/vps", body: true, desc: "新增 VPS"},
			"update": {method: "PUT", path: "/api/vps/{id}", body: true, desc: "改 VPS"},
			"delete": {method: "DELETE", path: "/api/vps/{id}", danger: true, desc: "删 VPS"},
			"check":  {method: "POST", path: "/api/vps/{id}/check", desc: "SSH 连通检查"},
		},
		[]string{"list", "get", "create", "update", "check", "delete"})
}
