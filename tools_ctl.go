package main

// 破甲、拦截、情报三组。

func armorGroup() *tgroup {
	return newGroup("artex_armor",
		"破甲：拒答规则、预设（含注入正文）、设置、归一化与改写",
		map[string]act{
			"status":          {method: "GET", path: "/api/armor/status", desc: "总览：规则、预设列表、注入面与开关"},
			"rules":           {method: "GET", path: "/api/armor/rules", desc: "规则列表"},
			"rule_create":     {method: "POST", path: "/api/armor/rules", body: true, desc: "新建规则"},
			"rule_update":     {method: "PUT", path: "/api/armor/rules/{id}", body: true, desc: "改规则"},
			"rule_toggle":     {method: "POST", path: "/api/armor/rules/{id}/toggle", desc: "启停规则"},
			"rule_del":        {method: "DELETE", path: "/api/armor/rules/{id}", danger: true, desc: "删规则"},
			"preset_create":   {method: "POST", path: "/api/armor/presets", body: true, desc: "新建预设（data 含 text 正文）"},
			"preset_active":   {method: "POST", path: "/api/armor/presets/active", body: true, desc: "设为生效预设，data {id}"},
			"preset_get":      {method: "GET", path: "/api/armor/presets/{id}", desc: "预设详情（含全文）"},
			"preset_update":   {method: "PUT", path: "/api/armor/presets/{id}", body: true, desc: "改预设正文"},
			"preset_apply":    {method: "POST", path: "/api/armor/presets/{id}/apply", desc: "应用预设"},
			"preset_del":      {method: "DELETE", path: "/api/armor/presets/{id}", danger: true, desc: "删预设"},
			"settings":        {method: "PUT", path: "/api/armor/settings", body: true, desc: "改破甲设置（开关/注入点）"},
			"normalize":       {method: "POST", path: "/api/armor/normalize", body: true, desc: "文本归一化测试"},
			"refusal_samples": {method: "GET", path: "/api/armor/refusal-samples", desc: "拒答样本库"},
			"refusal_test":    {method: "POST", path: "/api/armor/refusal-test", body: true, desc: "用样本试触发判定"},
			"fallback":        {method: "POST", path: "/api/armor/fallback", body: true, desc: "降级策略"},
			"ai_rewrite":      {method: "POST", path: "/api/armor/ai-rewrite", body: true, desc: "AI 改写"},
		},
		[]string{"status", "rules", "rule_create", "rule_toggle", "preset_get", "preset_update", "preset_active", "settings", "normalize", "refusal_samples", "refusal_test", "ai_rewrite"})
}

func interceptGroup() *tgroup {
	return newGroup("artex_intercept",
		"拦截与审批：工具调用规则、待决队列、历史、裁判模型、资产拦截",
		map[string]act{
			"rules":             {method: "GET", path: "/api/intercept/rules", desc: "拦截规则"},
			"rule_create":       {method: "POST", path: "/api/intercept/rules", body: true, desc: "新建拦截规则"},
			"rule_update":       {method: "PUT", path: "/api/intercept/rules/{id}", body: true, desc: "改规则"},
			"rule_toggle":       {method: "POST", path: "/api/intercept/rules/{id}/toggle", desc: "启停规则"},
			"rule_del":          {method: "DELETE", path: "/api/intercept/rules/{id}", danger: true, desc: "删规则"},
			"pending":           {method: "GET", path: "/api/intercept/pending", query: []string{"limit"}, desc: "待决审批队列"},
			"pending_get":       {method: "GET", path: "/api/intercept/pending/{id}", desc: "单条待决详情"},
			"decide":            {method: "POST", path: "/api/intercept/pending/{id}/decide", body: true, desc: `裁决，data {"decision":"approve"|"deny"}`},
			"history":           {method: "GET", path: "/api/intercept/history", query: []string{"limit", "offset"}, desc: "裁决历史"},
			"history_get":       {method: "GET", path: "/api/intercept/history/{id}", desc: "单条裁决记录"},
			"execution":         {method: "GET", path: "/api/intercept/history/{id}/execution", desc: "该裁决的执行结果"},
			"task":              {method: "GET", path: "/api/intercept/task/{taskID}", desc: "按任务查拦截（taskID=任务 id）"},
			"tool_config":       {method: "GET", path: "/api/intercept/tool-config", desc: "工具级拦截配置"},
			"tool_config_put":   {method: "PUT", path: "/api/intercept/tool-config", body: true, desc: "改工具级配置"},
			"judge":             {method: "GET", path: "/api/intercept/judge", desc: "裁判模型配置"},
			"judge_put":         {method: "PUT", path: "/api/intercept/judge", body: true, desc: "改裁判模型"},
			"judge_usage":       {method: "GET", path: "/api/intercept/judge/usage", desc: "裁判调用用量"},
			"asset_rules":       {method: "GET", path: "/api/asset-intercept/rules", desc: "资产拦截规则"},
			"asset_rule_create": {method: "POST", path: "/api/asset-intercept/rules", body: true, desc: "新建资产拦截规则"},
			"asset_rule_update": {method: "PUT", path: "/api/asset-intercept/rules/{id}", body: true, desc: "改资产拦截规则"},
			"asset_rule_del":    {method: "DELETE", path: "/api/asset-intercept/rules/{id}", danger: true, desc: "删资产拦截规则"},
			"asset_test":        {method: "POST", path: "/api/asset-intercept/test", body: true, desc: "资产匹配测试"},
		},
		[]string{"pending", "pending_get", "decide", "history", "rules", "rule_create", "rule_toggle", "tool_config", "judge", "asset_rules", "asset_test"})
}

func intelGroup() *tgroup {
	return newGroup("artex_intel",
		"情报：知识库、playbook、CVE/PoC 库与同步",
		map[string]act{
			"kb":              {method: "GET", path: "/api/kb", query: []string{"q", "limit"}, desc: "知识库检索（skills + hacktricks + pocs）"},
			"kb_stats":        {method: "GET", path: "/api/kb/stats", desc: "知识库统计"},
			"playbook":        {method: "GET", path: "/api/playbook", query: []string{"q", "limit"}, desc: "playbook 检索"},
			"playbook_create": {method: "POST", path: "/api/playbook", body: true, desc: "写 playbook 条目"},
			"playbook_harvest": {method: "POST", path: "/api/playbook/harvest", body: true, desc: "从任务收获 playbook"},
			"cve_search":      {method: "GET", path: "/api/cve/search", query: []string{"q", "limit", "offset"}, desc: "CVE/PoC 检索"},
			"cve_get":         {method: "GET", path: "/api/cve/{id}", desc: "CVE 详情（含 PoC）"},
			"cve_status":      {method: "GET", path: "/api/cve/status", desc: "CVE 库状态"},
			"cve_sync":        {method: "POST", path: "/api/cve/sync", body: true, desc: "同步 CVE 库"},
			"cve_sync_stop":   {method: "POST", path: "/api/cve/sync/stop", desc: "停止同步"},
			"cve_autosync":    {method: "GET", path: "/api/cve/autosync", desc: "自动同步设置"},
			"cve_autosync_put": {method: "PUT", path: "/api/cve/autosync", body: true, desc: "改自动同步"},
		},
		[]string{"kb", "kb_stats", "playbook", "cve_search", "cve_get", "cve_status", "cve_sync", "cve_autosync"})
}
