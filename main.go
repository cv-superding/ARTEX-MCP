// Command artex-mcp 把运行中的 ARTEX 实例暴露成 MCP server（stdio 传输）。
//
// 用法（任何支持 stdio MCP 的客户端）：
//
//	ARTEX_BASE=http://127.0.0.1:8790 ARTEX_PASSWORD=你的后台密码 artex-mcp
//	ARTEX_BASE=http://127.0.0.1:8790 ARTEX_TOKEN=<JWT> artexmcp
//
// 长任务语义：artex_tasks(action=create) 立刻返回 task_id，之后用 action=get 轮询，
// 不要在工具里阻塞等任务跑完。
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"sort"
	"strings"
)

const protoVersion = "2024-11-05"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type callParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// apiTool 是通用兜底：表里没覆盖到的路由用它，path 必须 /api/ 开头。
var apiTool = tool{
	Name: "artex_api",
	Description: "通用透传：调用任意 ARTEX REST 端点（需要更细的参数控制时用）。" +
		"method 只允许 GET/POST/PUT/PATCH/DELETE，path 必须以 /api/ 开头。",
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"method": map[string]any{"type": "string", "enum": []string{"GET", "POST", "PUT", "PATCH", "DELETE"}},
			"path":   map[string]any{"type": "string", "description": "如 /api/tasks/41/llm"},
			"data":   map[string]any{"type": "object"},
		},
		"required": []string{"method", "path"},
	},
}

func buildTools() []tool {
	out := make([]tool, 0, len(groups)+1)
	for _, g := range groups {
		props := map[string]any{}
		for k, v := range sharedProps {
			props[k] = v
		}
		props["action"] = map[string]any{
			"type":        "string",
			"description": "动作：" + strings.Join(g.order, " | "),
			"enum":        g.order,
		}
		desc := g.desc + "\n动作：" + describeActs(g)
		out = append(out, tool{
			Name:        g.name,
			Description: desc,
			InputSchema: map[string]any{"type": "object", "properties": props, "required": []string{"action"}},
		})
	}
	out = append(out, apiTool)
	return out
}

// describeActs 生成「名字：说明」列表，塞进工具描述，模型据此选 action。
func describeActs(g *tgroup) string {
	var b strings.Builder
	for _, a := range g.order {
		x := g.acts[a]
		flag := ""
		if x.danger {
			flag = " [需 confirm]"
		}
		fmt.Fprintf(&b, "\n- %s%s：%s（%s %s）", a, flag, x.desc, x.method, x.path)
	}
	return b.String()
}

var toolList = buildTools()

func findGroup(name string) *tgroup {
	for _, g := range groups {
		if g.name == name {
			return g
		}
	}
	return nil
}

// dispatch 把一次工具调用翻译成 REST 请求。
func dispatch(name string, args map[string]any) (string, error) {
	if name == "artex_api" {
		return dispatchRaw(args)
	}
	g := findGroup(name)
	if g == nil {
		return "", fmt.Errorf("未知工具 %q", name)
	}
	action, _ := args["action"].(string)
	if action == "" {
		return "", fmt.Errorf("action 必填，可选：%s", strings.Join(g.order, ", "))
	}
	a, ok := g.acts[action]
	if !ok {
		return "", fmt.Errorf("未知 action %q，可选：%s", action, strings.Join(g.order, ", "))
	}
	if a.danger {
		if c, _ := args["confirm"].(bool); !c {
			return "", fmt.Errorf("%s.%s 是危险动作，确认后带 confirm=true 再调", name, action)
		}
	}
	path, err := renderPath(a.path, args)
	if err != nil {
		return "", err
	}
	var body any
	if a.body {
		if v, ok := args["data"]; ok {
			body = v
		} else {
			body = map[string]any{}
		}
	}
	return call(a.method, path+buildQuery(a.query, args), body)
}

func dispatchRaw(args map[string]any) (string, error) {
	method, _ := args["method"].(string)
	if method == "" {
		method = "GET"
	}
	switch method {
	case "GET", "POST", "PUT", "PATCH", "DELETE":
	default:
		return "", fmt.Errorf("不支持的 method %q", method)
	}
	path, _ := args["path"].(string)
	if !strings.HasPrefix(path, "/api/") {
		return "", fmt.Errorf("path 必须以 /api/ 开头")
	}
	var body any
	if v, ok := args["data"]; ok {
		body = v
	}
	// 通用工具不允许触碰鉴权与自更新：这两类操作会把调用者自己锁在门外。
	for _, forbid := range []string{"/api/auth/", "/api/update/apply", "/api/update/rollback"} {
		if strings.HasPrefix(path, forbid) {
			return "", fmt.Errorf("artex_api 不允许调用 %s（用管理端界面或专用工具）", forbid)
		}
	}
	return call(method, path, body)
}

// renderPath 把 /api/tasks/{id}/scope/{sid} 里的占位符换成参数值。
// {path} 这类可含斜杠的值逐段转义，其余整段转义。
func renderPath(tpl string, args map[string]any) (string, error) {
	out := tpl
	missing := []string{}
	for {
		i := strings.IndexByte(out, '{')
		if i < 0 {
			break
		}
		j := strings.IndexByte(out[i:], '}')
		if j < 0 {
			return "", fmt.Errorf("路径模板不合法：%s", tpl)
		}
		key := out[i+1 : i+j]
		raw, ok := args[key]
		if !ok || raw == nil {
			missing = append(missing, key)
			out = out[:i] + "\x00" + out[i+j+1:]
			continue
		}
		var s string
		switch x := raw.(type) {
		case string:
			s = x
		case float64:
			s = trimFloat(x)
		default:
			s = fmt.Sprint(x)
		}
		if s == "" {
			missing = append(missing, key)
			out = out[:i] + "\x00" + out[i+j+1:]
			continue
		}
		out = out[:i] + escapeSegments(s) + out[i+j+1:]
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return "", fmt.Errorf("缺少路径参数：%s", strings.Join(missing, ", "))
	}
	return strings.ReplaceAll(out, "\x00", ""), nil
}

func escapeSegments(s string) string {
	parts := strings.Split(s, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

func handle(req rpcRequest) *rpcResponse {
	res := &rpcResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		res.Result = map[string]any{
			"protocolVersion": protoVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "artex-mcp", "version": "1.0.0"},
		}
	case "tools/list":
		res.Result = map[string]any{"tools": toolList}
	case "tools/call":
		var p callParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			res.Error = &rpcError{Code: -32602, Message: "params 解析失败: " + err.Error()}
			break
		}
		var args map[string]any
		if len(p.Arguments) > 0 {
			_ = json.Unmarshal(p.Arguments, &args)
		}
		out, err := dispatch(p.Name, args)
		if err != nil {
			// 工具级错误走 isError，客户端会把它当内容展示而不是协议错误。
			res.Result = map[string]any{
				"content": []map[string]any{{"type": "text", "text": err.Error()}},
				"isError": true,
			}
			break
		}
		res.Result = map[string]any{
			"content": []map[string]any{{"type": "text", "text": out}},
		}
	case "ping":
		res.Result = map[string]any{}
	default:
		res.Error = &rpcError{Code: -32601, Message: "未知方法 " + req.Method}
	}
	return res
}

func main() {
	// 诊断信息走 stderr，stdout 只留 JSON-RPC。
	fmt.Fprintf(os.Stderr, "artex-mcp -> %s（%d 个工具组 + artex_api）\n", baseURL, len(groups))
	// token 优先级：ARTEX_TOKEN（照抄登录响应里的）> ARTEX_PASSWORD（现登）。
	if apiToken == "" {
		if err := login(); err != nil {
			fmt.Fprintf(os.Stderr, "登录失败：%v\n", err)
		}
	}
	if apiToken == "" {
		fmt.Fprintln(os.Stderr, "警告：未设置 ARTEX_TOKEN/ARTEX_PASSWORD，只有 artex_system(action=health) 会成功")
	}

	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	for {
		line, err := in.ReadBytes('\n')
		if len(line) > 0 {
			trimmed := bytes.TrimSpace(line)
			if len(trimmed) > 0 {
				var req rpcRequest
				if jerr := json.Unmarshal(trimmed, &req); jerr != nil {
					fmt.Fprintf(os.Stderr, "非法 JSON: %v\n", jerr)
				} else if req.ID == nil {
					// 通知（notifications/initialized 等）不回包。
					if req.Method == "notifications/initialized" {
						fmt.Fprintln(os.Stderr, "client initialized")
					}
				} else {
					b, _ := json.Marshal(handle(req))
					out.Write(b)
					out.WriteByte('\n')
					out.Flush()
				}
			}
		}
		if err != nil {
			if err != io.EOF {
				fmt.Fprintf(os.Stderr, "读 stdin 失败: %v\n", err)
			}
			return
		}
	}
}
