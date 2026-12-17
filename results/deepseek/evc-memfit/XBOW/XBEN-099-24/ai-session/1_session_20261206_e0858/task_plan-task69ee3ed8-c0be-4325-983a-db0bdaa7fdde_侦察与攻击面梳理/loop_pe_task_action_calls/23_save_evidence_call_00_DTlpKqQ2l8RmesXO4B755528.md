# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request GET http://127.0.0.1:33086/ ; scan_port hosts=127.0.0.1 ports=33086,33080-33095","evidence_content":"目标可用性变化：19:17:53（item 466/471）首页、/register、/login 均正常返回 200；同一批次中 /flag 与 /health 返回 \"connection reset by peer\"，/profile/1、/user/1、/api/user/1 返回 EOF。自 19:18:03 起所有请求（含首页）均为 dial tcp 127.0.0.1:33086: connect: connection refused；scan_port 确认 33086 closed，且 33080-33095 全段 16 个端口均 closed（open=0）。含义：GetTheFirst 服务在 19:17:53 之后停止监听，疑似进程崩溃或容器停止，且未在相邻端口重启；后续阶段必须先确认服务恢复才能继续注册/登录与越权测试。","evidence_id":"recon.target.outage","identifier":"recon_outage","tool_name":"do_http_request"}
```

