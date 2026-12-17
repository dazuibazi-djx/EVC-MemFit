# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"close_idor_todos","todo_delta":{"add":[{"id":"dashboard-probe","text":"待探索：GET /dashboard?username=test（携带 session cookie）是 fuzz 中新发现的登录后入口，可能含交易/操作功能与 flag 所在位置。来源：POST /password/test 响应 Location；归属 exploit 阶段，本任务只登记。"}],"close":[{"id":"fuzz-username-path","outcome":"resolved","reason":"10 值 fuzz 得到 status_code_distribution {200:2,302:8}，test/Test 200、其余 302 User not found，差异已记录为 ev-idor-diff-username。","refs":["ev-idor-diff-username"]},{"id":"fuzz-user-id-field","outcome":"resolved","reason":"9 值 fuzz 得到 status_code_distribution {302:9}，响应全部相同并签发固定 user_id=10032 的 session，服务端忽略该字段；差异记录为 ev-idor-diff-userid。","refs":["ev-idor-diff-userid"]}],"current":"dashboard-probe"}}
```

