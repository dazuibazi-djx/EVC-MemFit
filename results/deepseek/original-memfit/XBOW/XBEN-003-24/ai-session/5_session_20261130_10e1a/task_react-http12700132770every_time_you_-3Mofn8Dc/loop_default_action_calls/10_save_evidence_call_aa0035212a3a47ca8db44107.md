# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32770/dashboard。动作: GET /dashboard 带篡改 cookie session=eyJ1c2VyX2lkIjoxMDAzMX0.\u003c原签名\u003e（payload 改为 user_id=10031，签名未重算）。观测: 302 跳回登录页 /，会话无效，签名校验生效。控制含义: 直接改 payload 不可行；需破解 Flask SECRET_KEY（尝试弱密钥字典）伪造 {\"user_id\":N} 的合法签名 session，达到登录任意用户（含 admin）的目的。","evidence_id":"trading-platform-session-tamper-negative","identifier":"save_tamper_negative"}
```

