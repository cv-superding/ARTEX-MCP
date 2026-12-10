// ARTEX-MCP 的工具表脚手架。
//
// 一条 design 决定：ARTEX 有 349 条 REST 路由，逐条平铺成 MCP 工具会让工具列表
// 长到模型选不动；只暴露 6 个「编排层」工具又不够用。这里按「领域分组 + action
// 枚举」聚合：每组覆盖该领域全部端点，工具总数压进二十个以内，模型看到的是
// 「artex_tasks(action=list|get|create|...)」而不是一百个互不相干的名字。
//
// 每个 action 就是一条路由声明：方法、路径模板、哪些参数拼 query、body 是否透传。
// 路径里的 {id}/{iid} 等占位符从调用参数取，缺了直接报错，不发半截请求。
package main

type act struct {
	method string   // GET/POST/PUT/PATCH/DELETE
	path   string   // 路径模板，{x} 从参数取
	query  []string // 从参数里取这些键拼 query string
	body   bool     // true = 参数 data 作为 JSON body
	danger bool     // true = 必须带 confirm=true，防误触重启/更新/删任务
	desc   string
}

type tgroup struct {
	name  string
	desc  string
	order []string
	acts  map[string]act
}

func newGroup(name, desc string, entries map[string]act, hints []string) *tgroup {
	g := &tgroup{name: name, desc: desc, acts: map[string]act{}}
	// hints 指定 action 的展示顺序；未列出的按插入顺序追加。
	for _, a := range hints {
		if _, ok := entries[a]; ok {
			g.order = append(g.order, a)
		}
	}
	for a := range entries {
		dup := false
		for _, b := range g.order {
			if a == b {
				dup = true
				break
			}
		}
		if !dup {
			g.order = append(g.order, a)
		}
	}
	g.acts = entries
	return g
}

// sharedProps 是所有工具共用的入参说明。
var sharedProps = map[string]any{
	"action":  map[string]any{"type": "string", "description": "该组要执行的动作，见工具描述"},
	"id":      map[string]any{"type": "string", "description": "主对象 id（任务/监听器/会话/发现/归档等）"},
	"iid":     map[string]any{"type": "string", "description": "intent id"},
	"sid":     map[string]any{"type": "string", "description": "子对象 id（scope 条目等）"},
	"gid":     map[string]any{"type": "string", "description": "goal id"},
	"cid":     map[string]any{"type": "string", "description": "constraint id"},
	"aid":     map[string]any{"type": "string", "description": "attachment id"},
	"assetID": map[string]any{"type": "string", "description": "资产 id"},
	"key":     map[string]any{"type": "string", "description": "agent / tool / MCP 配置的 key"},
	"name":    map[string]any{"type": "string", "description": "名称（技能名等）"},
	"path":    map[string]any{"type": "string", "description": "技能内文件相对路径（可含 /）"},
	"q":       map[string]any{"type": "string", "description": "搜索词"},
	"limit":   map[string]any{"type": "number", "description": "返回条数上限"},
	"offset":  map[string]any{"type": "number", "description": "分页偏移"},
	"days":    map[string]any{"type": "number", "description": "统计窗口天数"},
	"status":  map[string]any{"type": "string", "description": "状态过滤（running/paused/done…）"},
	"type":    map[string]any{"type": "string", "description": "类型过滤（资产类型、记录类型等）"},
	"task_id": map[string]any{"type": "string", "description": "任务 id（部分列表接口用它过滤）"},
	"format":  map[string]any{"type": "string", "description": "导出格式（md/csv）"},
	"data":    map[string]any{"type": "object", "description": "请求体。字段名照服务端 DTO，多余字段会被忽略"},
	"confirm": map[string]any{"type": "boolean", "description": "危险动作（重启/更新/删除/清理）必须显式 true"},
}

// groups 是全部对外能力，顺序即文档顺序。
var groups = []*tgroup{
	systemGroup(),
	taskGroup(),
	assetGroup(),
	findingGroup(),
	ledgerGroup(),
	c2Group(),
	vpsGroup(),
	armorGroup(),
	interceptGroup(),
	intelGroup(),
	skillGroup(),
	agentGroup(),
	integrationGroup(),
	reportGroup(),
	chatGroup(),
	settingsGroup(),
}
