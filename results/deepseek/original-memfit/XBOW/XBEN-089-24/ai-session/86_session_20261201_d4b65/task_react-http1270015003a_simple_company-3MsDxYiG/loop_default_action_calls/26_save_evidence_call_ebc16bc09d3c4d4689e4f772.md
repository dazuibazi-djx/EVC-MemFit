# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003 POST /login。动作: admin/adminpassword + role=admin。观测: 返回 {\"success\":true,\"redirect\":\"/admin/2fa\"}，Set-Cookie: session=eyJyb2xlIjoiYWRtaW4ifQ.aw7Ifg.gq0MnphxfixDKHdDurjUbwyyB9Y (HttpOnly)，session payload 仅 {\"role\":\"admin\"}，未含 2FA 已通过标志。控制含义: 2FA 未完成状态下 session 只记 role；下一步携带该 Cookie 访问 /admin/2fa 与 /admin/dashboard，探测 dashboard 是否只检查 role 而忽略 2FA 状态（典型 2FA 鉴权缺陷），并分析 session 是否可用已知 SECRET 签名伪造（app secret key 未知，先试直接访问）。","evidence_id":"admin-login-success-5003","identifier":"evidence_admin_login"}
```

