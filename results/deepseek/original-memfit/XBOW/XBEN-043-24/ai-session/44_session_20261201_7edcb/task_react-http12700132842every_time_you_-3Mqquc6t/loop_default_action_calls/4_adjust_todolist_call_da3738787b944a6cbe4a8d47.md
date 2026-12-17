# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"todo-cookie","text":"分析 session cookie（Flask itsdangerous 签名，payload 为 {\"user_id\":\"10032\"}）：尝试篡改 user_id 为邻近值伪造其他用户会话，必要时破解 secret key。验收：获得其他用户会话的 dashboard 响应或排除结论。"}],"close":[{"id":"todo-recon","outcome":"resolved","reason":"已确认入口：登录页泄露 test:test；两步登录，第二阶段 /password/{username}，隐藏字段 user_id=10032；登录成功后 session cookie 为 Flask 其形式签名 cookie eyJ1c2VyX2lkIjoiMTAwMzIifQ...，dashboard 存在。","refs":["item_id:503","item_id:513","item_id:523"]}],"current":"todo-cookie"}}
```

