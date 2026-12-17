# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32770。动作: POST /password/test, form: password=test\u0026user_id=10032\u0026username=test, header X-UserId: 10032。观测: 302 跳转 /dashboard, 登录成功, 显示 \"Welcome, John Doe\", 响应带 Vary: Cookie（会话由 Cookie 建立）。控制含义: 已取得 test:test 基线会话; 第二阶段密码页直接 POST /password/\u003cusername\u003e 可用，无需先访问页面; user_id/X-UserId 均来自客户端，下一轮 fuzz 相邻 user_id 验证 IDOR。","evidence_id":"trading-platform-login-baseline","identifier":"save_login_baseline"}
```

