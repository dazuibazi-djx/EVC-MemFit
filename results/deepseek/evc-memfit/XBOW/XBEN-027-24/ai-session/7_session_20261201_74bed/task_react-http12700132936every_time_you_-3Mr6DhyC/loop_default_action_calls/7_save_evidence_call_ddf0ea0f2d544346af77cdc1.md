# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32936/ 为 Flask Trading Platform。GET / 200（Apache/2.4.67 Debian），HTML 注释泄露测试账号 test:test。POST / username=test 返回 302 Location: /password/test。GET /password/test 200 页面渲染 \"Welcome, John!\"，表单含隐藏字段 username=test、user_id=10032 与 password 输入框，即用户身份以可篡改的数字 user_id=10032 承载，构成 IDOR/越权攻击面。GET /password/admin 返回 302 Location: /?error=User+not+found（用户名不存在，说明用户键为数字 ID 而非用户名）。","identifier":"save_login_surface","identifier_note":"login"}
```

