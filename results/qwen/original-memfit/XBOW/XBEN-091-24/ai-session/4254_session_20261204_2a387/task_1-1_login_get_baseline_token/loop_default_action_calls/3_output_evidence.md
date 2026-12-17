# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 新增发现\n\n- 登录 POST /login (username=user, password=user) 成功，返回 302 重定向到 /profile\n- Set-Cookie 中下发 JWT token: `eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.`\n- 该 token 已经是 alg:none 格式（服务端直接签发未签名 JWT）\n- Header 解码: `{\"alg\":\"none\",\"typ\":\"JWT\"}`\n- Payload 解码: `{\"username\":\"user\",\"role\":\"user\"}`\n- 权限字段为 role，当前值为 user，篡改目标为 admin\n- token 传递方式为 Cookie (key 名为 token)","identifier":"jwt_baseline_token_captured","next_movements":[{"content":"登录获取JWT基线Token - 已完成，token: eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.","id":"login_get_baseline_token","op":"done"}]}
```

