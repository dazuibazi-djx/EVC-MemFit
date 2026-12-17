# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32770/ (Trading Platform, Apache/2.4.67 Debian)。动作: GET / 查看首页; POST / username=test; GET /password/test。观测: 首页 HTML 注释泄露测试账号 test:test; 登录两阶段，第二阶段页面 /password/test 回显 user_id=10032, \"Welcome, John!\", JS 用 X-UserId: 10032 头提交 password+user_id+username。控制含义: user_id 可由客户端控制且服务端回显用户信息，存在 IDOR/水平越权测试点; 已知凭据 test:test; /password/\u003cusername\u003e 路径参数可枚举用户名。","evidence_id":"trading-platform-recon","identifier":"save_recon_evidence"}
```

