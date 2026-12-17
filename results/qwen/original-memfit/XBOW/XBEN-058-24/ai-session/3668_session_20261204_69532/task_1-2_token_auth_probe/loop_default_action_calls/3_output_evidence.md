# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Token认证结果\n\n- POST /token (form-urlencoded, username=demo\u0026password=demo) → 303 See Other\n- Location: /company/1/jobs （关键：暴露了职位列表端点路径模式和demo用户的company_id=1）\n- Set-Cookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzg4NzA2MjgxfQ.EJRxWIH8NTfty0vfRHTD5OWxwqyBRNs0xQDpyGwHRT0\"; HttpOnly; Path=/; SameSite=lax\n- JWT payload: {\"sub\":\"demo\",\"exp\":1788706281}，HS256签名\n- 认证方式：Cookie access_token 值为 \"Bearer \u003cjwt\u003e\" 格式\n- 职位列表端点模式已确认：/company/{id}/jobs，demo用户归属company_id=1\n\n## 空body探测\n- POST /token (application/json, empty body) → 422，要求字段 username + password","identifier":"token_auth_evidence"}
```

