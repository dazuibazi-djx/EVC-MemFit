# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"login_cap","text":"向 POST http://127.0.0.1:5003/login 提交 username=user\u0026password=user，捕获 Set-Cookie/响应体中的 JWT 原文（来源：任务目标；验收：HTTP 报文含 eyJ 开头的 token）"},{"id":"parse_jwt","text":"用 jwt_analyze 解析捕获的 JWT，输出 header.alg 与 payload 字段（username/role）（来源：契约 jwt_decoded；验收：工具输出包含 alg 与 claims）"}],"current":"login_cap"}}
```

