# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003：POST /login (form: username=user\u0026password=user) 返回 302 → /profile，Set-Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiZXNlciJ9... 实际 payload 为 {\"username\":\"user\",\"role\":\"user\"}，header 为 {\"alg\":\"none\",\"typ\":\"JWT\"}，签名段为空。控制含义：未签名 JWT，可伪造 role=admin 提权。","evidence_id":"jwt_alg_none_token","identifier":"save_jwt_evidence"}
```

