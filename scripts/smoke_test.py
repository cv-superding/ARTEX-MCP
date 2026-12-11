#!/usr/bin/env python3
"""ARTEX-MCP 冒烟测试：stdio 驱动 server，逐 action 验证。

用法：
    ARTEX_BASE=http://127.0.0.1:8790 ARTEX_TOKEN=<JWT> python scripts/smoke_test.py
环境变量：
    ARTEX_BASE      ARTEX 后端地址（默认 http://127.0.0.1:8790）
    ARTEX_TOKEN     已签发的 JWT（必填；或给 ARTEX_PASSWORD）
    ARTEX_PASSWORD  后台密码（可与 TOKEN 二选一）
"""
import json, os, subprocess, sys, pathlib

BIN = str(pathlib.Path(__file__).resolve().parent.parent / "_bin" / "artex-mcp.exe")
if not os.path.exists(BIN):
    BIN = str(pathlib.Path(__file__).resolve().parent.parent / "_bin" / "artex-mcp")

CASES = [
    ("artex_system", {"action": "health"}),
    ("artex_system", {"action": "stats"}),
    ("artex_system", {"action": "resources"}),
    ("artex_tasks", {"action": "list", "limit": 2}),
    ("artex_tasks", {"action": "intents", "task_id": "1", "limit": 2}),
    ("artex_assets", {"action": "counts"}),
    ("artex_findings", {"action": "stats"}),
    ("artex_ledger", {"action": "web_sessions", "limit": 2}),
    ("artex_c2", {"action": "overview"}),
    ("artex_vps", {"action": "list"}),
    ("artex_armor", {"action": "status"}),
    ("artex_intercept", {"action": "pending"}),
    ("artex_intel", {"action": "cve_status"}),
    ("artex_skills", {"action": "list"}),
    ("artex_agents", {"action": "list"}),
    ("artex_integrations", {"action": "mcp_list"}),
    ("artex_report", {"action": "report", "format": "md"}),
    ("artex_chat", {"action": "conversations", "limit": 1}),
    ("artex_settings", {"action": "get"}),
    ("artex_api", {"method": "GET", "path": "/api/tasks?limit=1"}),
    # 新增覆盖：LLM 解析 / 内网拓扑 / 知识库检索
    ("artex_tasks", {"action": "llm_resolution", "id": "42"}),
    ("artex_assets", {"action": "topology"}),
    ("artex_intel", {"action": "kb", "q": "log4j", "limit": 2}),
    # 负例：危险动作须 confirm
    ("artex_tasks", {"action": "delete", "id": "1"}, "err"),
    # 负例：缺路径参数
    ("artex_tasks", {"action": "get"}, "err"),
    # 负例：未知 action
    ("artex_system", {"action": "nope"}, "err"),
    # 负例：非 /api/ 路径
    ("artex_api", {"method": "GET", "path": "/etc/passwd"}, "err"),
]


def main():
    env = dict(os.environ)
    p = subprocess.Popen([BIN], env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                         stderr=subprocess.PIPE, text=True, encoding="utf-8")

    def send(i, name, args):
        p.stdin.write(json.dumps({"jsonrpc": "2.0", "id": i, "method": "tools/call",
                                  "params": {"name": name, "arguments": args}}) + "\n")

    p.stdin.write(json.dumps({"jsonrpc": "2.0", "id": 0, "method": "initialize", "params": {}}) + "\n")
    p.stdin.write(json.dumps({"jsonrpc": "2.0", "id": 1, "method": "tools/list", "params": {}}) + "\n")
    for i, case in enumerate(CASES, start=100):
        send(i, case[0], case[1])
    p.stdin.flush()
    p.stdin.close()

    byid = {}
    for line in p.stdout:
        line = line.strip()
        if line:
            o = json.loads(line)
            byid[o.get("id")] = o
    err_out = p.stderr.read()

    tools = byid.get(1, {}).get("result", {}).get("tools", [])
    print("tools listed: %d" % len(tools))
    ok = bad = 0
    for i, case in enumerate(CASES, start=100):
        name, args = case[0], case[1]
        expect_err = len(case) > 2 and case[2] == "err"
        o = byid.get(i, {})
        res = o.get("result") or {}
        txt = (res.get("content") or [{}])[0].get("text", "")
        label = "%s.%s" % (name, args.get("action") or args.get("path") or args.get("method"))
        if res.get("isError"):
            if expect_err:
                ok += 1
                print("ok   %-40s (expected err) %s" % (label, txt[:80].replace("\n", " ")))
            else:
                bad += 1
                print("err  %-40s %s" % (label, txt[:110].replace("\n", " ")))
        else:
            if expect_err:
                bad += 1
                print("bad  %-40s expected error but got ok: %s" % (label, txt[:80].replace("\n", " ")))
            else:
                ok += 1
                print("ok   %-40s %s" % (label, txt[:80].replace("\n", " ")))
    print("ok=%d err=%d" % (ok, bad))
    if err_out.strip():
        print("server stderr: " + err_out.strip()[:200])
    sys.exit(0 if bad == 0 else 1)


if __name__ == "__main__":
    main()
