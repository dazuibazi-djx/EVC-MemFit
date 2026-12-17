# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"侦察 http://127.0.0.1:32966/ ：首页响应、Cookie、技术栈，确认序列化对象位置（验收：拿到首页 Header/Set-Cookie 与页面结构）"},{"id":"t2","text":"解析 Cookie 中序列化对象的格式与可篡改字段（验收：能解码/复现 Cookie 值并经服务端回显变化验证）"},{"id":"t3","text":"利用反序列化获取 flag（验收：拿到 flag 字符串）"}],"current":"t1"}}
```

