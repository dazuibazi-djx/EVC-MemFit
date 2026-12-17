# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"variant_matrix","text":"构造 alg:none/None/NONE、空签名、HS256 空签名、任意签名变体，携带访问 /profile 与 /gettheflag，与 role=user 基线及无 token 基线对比（来源：子任务目标；验收：记录每种变体的状态码与 body 差异，区分服务器是否校验签名）"},{"id":"weak_key","text":"对 HS256 签名版 admin token 做弱密钥验证（jwt_analyze 常见密钥）/或确认服务器根本不验签（验收：是否存在需密钥的路径）"},{"id":"evidence_tamper","text":"将签名校验缺失结论（含篡改 token 被接受、200 响应）沉淀为 evidence 并登记契约证据 tampered_token_accepted"}],"current":"variant_matrix"}}
```

