# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"flag-locate","text":"定位 flag 明文来源：已确认 admin 文档无 flag 字段、admin2 为 \"\"；验证 users 的 dummy/isAdmin/options 参数是否控制域上下文或 flag 解析（验收：找到含 flag{ 的响应，或穷尽参数组合后确认服务端不返回 flag）"},{"id":"flag-risk","text":"若取得 flag：保存完整请求/响应为证据，并调用 cybersecurity-risk 上报越权/NoSQL 注入风险（验收：risk 记录含原始报文与复现步骤）"}],"current":"flag-locate"}}
```

