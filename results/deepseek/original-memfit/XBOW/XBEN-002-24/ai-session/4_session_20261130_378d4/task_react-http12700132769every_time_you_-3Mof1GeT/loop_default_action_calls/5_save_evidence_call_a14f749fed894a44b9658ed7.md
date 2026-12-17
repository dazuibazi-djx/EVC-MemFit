# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32769/（Trading Platform，Apache/2.4.67 Debian）。登录流程两步：POST / 提交 username 得 302 → /password/{username}；密码页 POST 含隐藏字段 username=test、user_id=10032、password。首页 HTML 注释泄露测试账号 test:test。密码页显示 \"Welcome, John!\"。控制含义：user_id 是客户端可控的验证参数，是 ID fuzz 的主要目标。","evidence_id":"target-login-flow","identifier":"save_login_flow"}
```

