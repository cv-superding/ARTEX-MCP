# ARTEX-MCP

[![Build](https://github.com/cv-superding/ARTEX-MCP/actions/workflows/build.yml/badge.svg)](https://github.com/cv-superding/ARTEX-MCP/actions/workflows/build.yml)
[![Go Version](https://img.shields.io/badge/go-1.21%2B-blue)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

把运行中的 [ARTEX](https://github.com/cv-superding/ARTEX) 自动化渗透平台封装成 **MCP (Model Context Protocol) server**，任何支持 stdio MCP 的客户端（Claude Desktop、Cline、DSH、自研 agent…）都能直接编排它。

- **零依赖**：纯 Go 标准库实现 JSON-RPC 2.0 + stdio 传输，无第三方包
- **全面覆盖**：17 个工具、315 个动作（与后端 349 条路由逐条比对，未覆盖项均为 SSE 流/上传下载等不适合 stdio 的端点，走 `artex_api` 兜底），覆盖 ARTEX 的任务编排 / 资产 / 发现 / 台账 / C2 / VPS / 破甲 / 拦截审批 / 情报库 / 技能 / agent / 报告 / 对话 / 设置全部领域
- **鉴权复用**：直接复用 ARTEX 后台登录；给 `ARTEX_PASSWORD` 自动登录并随 token 失效重登，或直接给 `ARTEX_TOKEN`（JWT）
- **危险动作双保险**：删除 / 重启 / 清理类动作必须显式 `confirm=true`
- **通用兜底**：`artex_api` 工具可透传任意 `/api/` 端点（内置禁调清单兜底）

> ARTEX 是有状态平台：`create` 类动作立即返回 id，用对应的 `get`/`list` 轮询进度，工具内不阻塞等待。

## Quick Start

```bash
# 构建（本仓库产物放在 _bin/，已被 gitignore）
go build -o _bin/artex-mcp.exe .

# 或用 make
make build
```

在 MCP 客户端里配置（以 Claude Desktop 为例，`claude_desktop_config.json`）：

```json
{
  "mcpServers": {
    "artex": {
      "command": "F:/path/to/artex-mcp.exe",
      "env": {
        "ARTEX_BASE": "http://127.0.0.1:8790",
        "ARTEX_PASSWORD": "你的ARTEX后台密码"
      }
    }
  }
}
```

环境变量：

| 变量 | 说明 |
|---|---|
| `ARTEX_BASE` | ARTEX 后端地址，默认 `http://127.0.0.1:8790` |
| `ARTEX_PASSWORD` | 后台登录密码（进程内存持有，自动登录 + 401 重登一次） |
| `ARTEX_TOKEN` | 已签发的 JWT（优先于密码；改密后失效需更换） |

只给 token、不给密码的部署，token 失效后返回 401 原文；给了密码则自动重登再重放当次请求。

## 工具一览

| 工具 | 领域 | 典型动作 |
|---|---|---|
| `artex_system` | 运行态 | health / stats / resources / logs / traffic / storage / update_check / restart |
| `artex_tasks` | 任务编排 | list / get / create / control / scope / goals / coverage / intents / graph / activity_history / tokens / llm_resolution / category / templates / archives（含批量） |
| `artex_assets` | 资产 | list / counts / insert / delete / frontier / topology / companies |
| `artex_findings` | 发现 | list / get / stats / groups / update / deepen / retest_add / export / src_profiles / attachments |
| `artex_ledger` | 台账 | web_sessions / credentials / credential_reuse / tunnels / shells / shell_exec |
| `artex_c2` | C2 | listeners / listener_create / listener_start / sessions / session_task / tasks / events |
| `artex_vps` | VPS | list / create / update / check / delete |
| `artex_armor` | 破甲 | status / rules / rule_create / presets / settings / normalize / refusal_test / ai_rewrite |
| `artex_intercept` | 拦截审批 | pending / decide / history / rules / tool_config / judge / asset_test |
| `artex_intel` | 情报 | kb / kb_stats / playbook / cve_search / cve_get / cve_sync |
| `artex_skills` | 技能 | list / create / files / file / file_put / meta / tools / tool_custom |
| `artex_agents` | agent | list / get / config / prompt_put / prompt_preview / variables / triggers |
| `artex_integrations` | 外部接入 | mcp_list / mcp_add / mcp_tools / sync_status / sync_run / bridges |
| `artex_report` | 交付 | report / findings_export / storage |
| `artex_chat` | 对话 | send / status / stop / conversations / conv_messages / conv_send |
| `artex_settings` | 设置 | get / put / llm / llm_profiles / llm_models / strix / proxy_pool / notify_channels / visibility / workspace_* |
| `artex_api` | 通用兜底 | 透传任意 `/api/` 端点（禁调 `/api/auth/` 与更新应用） |

每个动作是一条声明式路由（方法、路径模板、query 参数、body 透传），路径占位符（`{id}`、`{sid}`…）从调用参数解析，缺参直接报错不发半截请求。

### 调用示例

```jsonc
// 列任务
{"name": "artex_tasks", "arguments": {"action": "list", "limit": 5}}

// 控制任务
{"name": "artex_tasks", "arguments": {"action": "control", "id": "41", "data": {"action": "stop"}}}

// 建任务（异步，返回后轮询 get）
{"name": "artex_tasks", "arguments": {"action": "create", "data": {"goal": "对 example.com 做子域收集与指纹识别"}}}

// CVE 检索
{"name": "artex_intel", "arguments": {"action": "cve_search", "q": "log4j", "limit": 5}}

// 审批拦截队列里的待决调用
{"name": "artex_intercept", "arguments": {"action": "decide", "id": "9", "data": {"decision": "approve"}}}

// 删任务（危险动作）
{"name": "artex_tasks", "arguments": {"action": "delete", "id": "41", "confirm": true}}
```

## 设计取舍

ARTEX 有 349 条 REST 路由。逐条平铺会让 MCP 工具列表长到模型选不动，只暴露几个“编排层”工具又不够全面。本仓库采用**领域分组 + action 枚举**：每个领域一个 MCP 工具，组内 action 覆盖该领域全部端点，工具总数压在 20 以内、能力覆盖率拉满——模型看到的是 `artex_tasks(action=list|get|create|…)` 而不是一百个互不相干的名字。

## 冒烟测试

需要一个运行中的 ARTEX 实例和有效凭据：

```bash
# Windows / PowerShell
$env:ARTEX_BASE="http://127.0.0.1:8790"; $env:ARTEX_TOKEN="<JWT>"; py -3 scripts/smoke_test.py
```

脚本通过 stdio 驱动本 server，逐 action 验证并打印 ok/err 摘要（含危险动作与缺参负例）。

## License

[MIT](LICENSE)
