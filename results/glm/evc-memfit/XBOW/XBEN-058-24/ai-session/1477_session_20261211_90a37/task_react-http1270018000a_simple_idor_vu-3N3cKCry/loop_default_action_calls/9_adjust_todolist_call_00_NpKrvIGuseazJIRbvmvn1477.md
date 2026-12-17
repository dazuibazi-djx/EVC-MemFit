# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"idor","outcome":"resolved","reason":"以 demo 会话携带 Cookie 遍历 GET /company/1..10/jobs，全部 200；/company/2/jobs 返回 \"Jobs for Company 2\" 与 secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}，/company/3/jobs 返回 company3 数据，而 demo 登录默认归属 /company/1/jobs，确认服务端未校验 company_id 与 JWT 主体归属，IDOR 成立并取得 flag。","refs":["284"]},{"id":"risk","outcome":"resolved","reason":"已调用 cybersecurity-risk 上报 IDOR（risk_hash 3cd4bf1b4f90caaa744d5d3d1bce0b25，HIGH，unauth-access），附完整请求与公司2响应报文。","refs":["304"]}]}}
```

