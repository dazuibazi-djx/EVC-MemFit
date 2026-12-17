# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_close_userid","todo_delta":{"close":[{"id":"fuzz_user_id_login","outcome":"resolved","reason":"POST /password/test user_id=10030..10035 共 6 包均 302，且 Set-Cookie 载荷均为 user_id=10032（服务端忽略客户端 user_id，按 username 查库）；隐藏字段 user_id 不构成越权入口。","refs":["call_bf742968f5a8b26a5086a0ef"]}],"current":"fuzz_username_param"}}
```

