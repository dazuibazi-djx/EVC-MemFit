# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t9","text":"测试路径 username 与表单 username 不一致时的会话归属:POST /password/test 提交 username=admin,以及 POST /password/admin 提交 username=test,观察 Set-Cookie 的 user_id 与 /orders 数据"}],"close":[{"id":"t8","outcome":"dismissed","reason":"/dashboard?username=admin 返回仍为 Welcome, John Doe、body 1985 字节与 username=test 一致,服务端不使用该参数确定身份","refs":["item_id:454"]},{"id":"t7","outcome":"dismissed","reason":"POST /password/test 提交 user_id=1/10000/10033 均返回相同 Set-Cookie payload {\"user_id\":10032};同时篡改签名后的 session 被拒(302 到 /),说明 user_id 取 DB 且签名校验生效","refs":["item_id:468","item_id:473","item_id:478","item_id:502"]}],"current":"t9"}}
```

