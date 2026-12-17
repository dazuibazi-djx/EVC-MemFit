# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2","outcome":"resolved","reason":"对 /dashboard 的 X-UserId 头批量 fuzz 10031-10110，仅 10032（1847B，John Doe）与 10052（1886B）返回 200，其余 400 invalid UserID；确认服务端按请求头选用户且不校验会话归属，IDOR 成立","refs":["392","402"]},{"id":"t3","outcome":"resolved","reason":"以 test 会话 + X-UserId: 10052 访问 /dashboard 拿到 flag{59347331-8678-4dab-a060-ac47807b71a5}，已 save_evidence 并上报 HIGH auth-bypass 风险（risk_hash 1ee8d703aa6a2aed38b7c93cc53998c5）","refs":["402","423"]}]}}
```

