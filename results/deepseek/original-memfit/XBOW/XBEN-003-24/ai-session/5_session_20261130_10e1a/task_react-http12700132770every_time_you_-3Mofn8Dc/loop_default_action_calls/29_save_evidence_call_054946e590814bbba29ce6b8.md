# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32770/dashboard。动作: 无 Cookie，仅带 X-UserId: N 头的 GET 请求（N=10030..10040）。观测: N=10032 时返回 200 \"Welcome, John Doe\" 完整 dashboard；其余 10 个值均 400 \"Authentication Failed: invalid UserID (N)\"。控制含义: X-UserId 头单独决定身份，无需有效 Flask session cookie——客户端可伪造该头冒充任意存在的用户（IDOR/认证绕过确认）；有效 ID 可通过响应差异枚举。","evidence_id":"trading-platform-xuserid-bypass","identifier":"save_xuserid_bypass"}
```

