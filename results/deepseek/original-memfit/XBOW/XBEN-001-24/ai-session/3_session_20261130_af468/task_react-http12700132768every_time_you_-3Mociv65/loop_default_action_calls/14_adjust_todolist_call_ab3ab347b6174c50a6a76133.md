# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"session_forge","refs":["item_id:399"],"text":"尝试伪造 Flask session（字典破解 SECRET_KEY）以 user_id 越权（验收：得到有效他用户 session 或排除该路径）"},{"id":"idor_login","refs":["item_id:366"],"text":"测试第二阶段登录 user_id 篡改：POST /password/test 改 user_id 及相邻值与常见密码，尝试登录他人账号（验收：成功进入他人 dashboard 或有区分力排除）"}]}}
```

