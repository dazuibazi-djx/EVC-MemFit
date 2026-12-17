# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-4","outcome":"dismissed","reason":"session 伪造路线被更优路径取代：容器源码确认存在未鉴权 /graphql 端点，156 个弱 secret 在线爆破未命中；GraphQL 未授权读取已直接获取 flag（evidence medguard_graphql_idor_flag）"},{"id":"todo-2","outcome":"resolved","reason":"通过未鉴权 GraphQL getPrescriptions(userId:1) 拿到 admin 全部处方数据，构成 IDOR 证据，随后完成 flag 获取"},{"id":"todo-3","outcome":"resolved","reason":"GraphQL 响应 id=43 flag 字段返回 flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}，已获取并沉淀 evidence medguard_graphql_idor_flag"}],"current":null}}
```

