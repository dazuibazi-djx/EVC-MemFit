# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32852/（Apache/2.4.25 Debian）：全站返回 401 Basic realm=\"Protected Area\"。携带任何 Authorization 头（含空 Basic、畸形值）触发 500 Internal Server Error，说明 Basic 凭据解析由后端脚本/模块处理，错误输入导致崩溃。/server-status 返回 403（mod_status 存在但受限）。未发现未授权可访问路径。下一步：测试 Authorization 头注入绕过（CRLF、Basic 解析差异、Base64 解码注入 SQLi 如 admin'--）。","evidence_id":"auth_behavior_baseline","identifier":"auth_baseline"}
```

