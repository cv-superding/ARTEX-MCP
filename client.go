package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var (
	baseURL  = strings.TrimRight(envOr("ARTEX_BASE", "http://127.0.0.1:8790"), "/")
	apiToken = os.Getenv("ARTEX_TOKEN")
	httpCli  = &http.Client{Timeout: 90 * time.Second}
)

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// call 打一次 ARTEX REST。
//
// 401 会先重登一次再重放：token 是 JWT，改密码后全部失效，而 MCP 客户端往往
// 长期挂着一个进程。只给了 ARTEX_TOKEN 的部署没有重登能力，401 原样返回。
func call(method, path string, body any) (string, error) {
	out, code, err := do(method, path, body)
	if err != nil {
		return "", err
	}
	if code != http.StatusUnauthorized || os.Getenv("ARTEX_PASSWORD") == "" {
		return finish(out, code)
	}
	if lerr := login(); lerr != nil {
		return "", fmt.Errorf("HTTP 401 且重登失败: %v", lerr)
	}
	out, code, err = do(method, path, body)
	if err != nil {
		return "", err
	}
	return finish(out, code)
}

func finish(out string, code int) (string, error) {
	if code >= 400 {
		return "", fmt.Errorf("HTTP %d: %s", code, truncate(out, 600))
	}
	return out, nil
}

func do(method, path string, body any) (string, int, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return "", 0, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, baseURL+path, rdr)
	if err != nil {
		return "", 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if apiToken != "" {
		req.Header.Set("Authorization", "Bearer "+apiToken)
	}
	resp, err := httpCli.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	return string(raw), resp.StatusCode, nil
}

// login 用 ARTEX_PASSWORD 换一个 JWT。密码只在进程内存里。
func login() error {
	pw := os.Getenv("ARTEX_PASSWORD")
	if pw == "" {
		return fmt.Errorf("ARTEX_PASSWORD 未设置")
	}
	b, _ := json.Marshal(map[string]string{"password": pw})
	req, err := http.NewRequest("POST", baseURL+"/api/auth/login", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpCli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(string(raw), 200))
	}
	var v struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &v); err != nil || v.Token == "" {
		return fmt.Errorf("登录响应里没有 token")
	}
	apiToken = v.Token
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// buildQuery 按声明的键收集 query 参数，跳过空值。
func buildQuery(keys []string, args map[string]any) string {
	if len(keys) == 0 {
		return ""
	}
	v := url.Values{}
	for _, k := range keys {
		raw, ok := args[k]
		if !ok || raw == nil {
			continue
		}
		switch x := raw.(type) {
		case string:
			if x != "" {
				v.Set(k, x)
			}
		case float64:
			v.Set(k, trimFloat(x))
		case bool:
			v.Set(k, fmt.Sprint(x))
		}
	}
	if len(v) == 0 {
		return ""
	}
	return "?" + v.Encode()
}

func trimFloat(f float64) string {
	if f == float64(int64(f)) {
		return fmt.Sprint(int64(f))
	}
	return fmt.Sprint(f)
}
