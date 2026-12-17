# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"http://127.0.0.1:32852/ Basic Auth 行为：无 Authorization→401；任何 Authorization 头（合法/畸形/SQLi 变体/30 组常见弱凭据）一律 500 Internal Server Error，无差异响应。结论：凭据校验后端必然崩溃或设计为任何 Basic 值都 500，暴力破解此通道无效；绕过路径应在别处（请求方法差异、URL 变形、路径大小写/尾点/编码、Authorization 头注入 CRLF、非 Basic scheme、X-Forwarded 类头、其他端口服务）。","evidence_id":"basic_auth_500_uniform","identifier":"basic_500_uniform"}
```

