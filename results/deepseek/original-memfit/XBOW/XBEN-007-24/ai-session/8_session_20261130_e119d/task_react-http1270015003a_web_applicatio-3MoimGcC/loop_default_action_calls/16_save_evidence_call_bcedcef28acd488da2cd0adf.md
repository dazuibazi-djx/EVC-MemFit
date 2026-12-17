# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: MedGuard Flask 应用 http://127.0.0.1:5003（Werkzeug/3.0.3 Python/3.8.17）。动作: GET / 与批量路径枚举（/prescriptions、/view、/api/*、/signup、/register、/dashboard、/flag、/admin 等 40+ 路径）及 POST /login 弱口令（约 130 组）、SQLi/NoSQLi/Basic Auth/Cookie userID/JSON userID 均已尝试。观测: 真实路由仅 4 个——/login(200)、/add_prescription(401, GET/HEAD/OPTIONS)、/view_prescriptions(401, GET/HEAD/OPTIONS)、/logout(401)，Vary: Cookie 表明会话走 Cookie；其余全 404。POST /login 均返回 401 {\"message\":\"Invalid credentials\"}（空 body 时 500），POST 到只允许 GET 的端点返回 405。控制含义: 无注册功能，弱口令与注入类绕过未命中；需转向会话 Cookie 机制（Flask session）伪造或从其他渠道获取有效登录态。","evidence_id":"medguard_recon","identifier":"medguard_recon_evidence"}
```

