# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:5003 (Flask/Werkzeug 3.0.6 Python/3.8.17, PayMeBack 应用)。动作：POST /login 测试 admin/admin、admin/password、admin/123456、admin' OR '1'='1、user/user。观测：admin 系列全部返回 200 \"Invalid credentials\"；user:user 返回 302 -\u003e /transactions，登录成功，会话 Cookie session=eyJfZnJlc2giOmZhbHNlfQ.aw7KpA... (Flask session cookie)。控制含义：默认弱凭据 user/user 有效（风险待上报）；已获认证会话；/remind?date= 为潜在注入面。","evidence_id":"paymeback-weak-creds","identifier":"evidence_weak_creds"}
```

