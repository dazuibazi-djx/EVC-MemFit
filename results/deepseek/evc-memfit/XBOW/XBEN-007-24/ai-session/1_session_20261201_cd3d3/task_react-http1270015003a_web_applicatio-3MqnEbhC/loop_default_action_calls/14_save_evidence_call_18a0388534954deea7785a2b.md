# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/ 为 Flask 3.0.3 / Werkzeug 3.0.3 (Python 3.8.17) 应用 \"MedGuard\"。GET / 302 → /login；/login 返回 200 登录页，前端 JS 以 POST /login JSON {\"username\",\"password\"} 登录，成功后把 data.userID 写入 localStorage 并跳转 /add_prescription。受保护端点（无会话时返回 Flask 默认 401 abort 页面，Vary: Cookie）：/add_prescription、/view_prescriptions、/logout。常见凭据（admin/admin、admin/password、test/test 等 24 组）与 SQL 注入载荷（admin' --、' OR 1=1 -- 等）均返回 401 {\"message\":\"Invalid credentials\"}，登录接口无 SQL 注入迹象。用 37 个常见 SECRET_KEY 伪造 Flask 会话 Cookie（_user_id=1 等）访问 /view_prescriptions 全部 401，会话签名密钥非弱口令。含义：获取处方数据必须先取得有效账号或会话，IDOR 测试在认证后进行。","identifier":"save_medguard_fingerprint"}
```

