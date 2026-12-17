# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## JWT 结构解析结论（子任务 1-2）\n- 原始 JWT（登录 Set-Cookie 下发）：`eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.`\n- Header：`{\"alg\":\"none\",\"typ\":\"JWT\"}`，alg=none，无签名保护（CRITICAL）。\n- Payload：`{\"username\":\"user\",\"role\":\"user\"}`，角色字段为 `role`，身份字段为 `username`。\n- 签名段：空（token 以尾点结尾），jwt_analyze 确认 ALG_NONE，无 exp 过期声明。\n- 篡改基线：伪造 token 构造规则 = header 保持 `{\"alg\":\"none\",\"typ\":\"JWT\"}`，payload 改 `role:admin`，签名段留空；传递方式为 Cookie: token=...。","identifier":"jwt_struct_analysis_evidence","next_movements":[{"content":"构造 role=admin 空签名伪造 token，携带 Cookie: token 访问 /profile 验证提权，对照原始 user token","id":"task_forge_admin_jwt_visit_profile","op":"add"}]}
```

