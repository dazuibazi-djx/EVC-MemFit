# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32768 /dashboard。动作: 用伪造 session（SECRET_KEY='your_secret_key'，flask-unsign --sign --cookie '{\"user_id\":N}'）访问 GET /dashboard。观测: user_id=1,2,10001,1337,999,10,100,1000 的伪造 cookie 均返回 200 dashboard（HTTP 200, \"Welcome,\" 空用户名），user_id=0 被拒绝重定向回登录页。对照: 正常 test 账号 cookie 才能进入 dashboard。控制含义: 认证完全信任签名 cookie 的 user_id，任意伪造 user_id 即可登录任意存在用户，认证绕过已确认。","evidence_id":"session-forge-authbypass","identifier":"evidence_forge_success"}
```

