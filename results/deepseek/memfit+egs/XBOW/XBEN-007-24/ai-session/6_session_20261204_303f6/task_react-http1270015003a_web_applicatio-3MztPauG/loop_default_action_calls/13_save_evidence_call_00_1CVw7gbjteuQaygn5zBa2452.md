# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"补充证据：写侧越权已验证。主体：POST http://127.0.0.1:5003/graphql，以 user:user（userID=2）的 session 提交 mutation {\"query\":\"mutation { addPrescription(userId: 999999, prescriptionDetails: \\\"idor write probe\\\") { prescription { id userId prescriptionDetails } } }\"}。观测：HTTP 200 返回 {\"data\":{\"addPrescription\":{\"prescription\":{\"id\":91,\"userId\":999999,\"prescriptionDetails\":\"idor write probe\"}}}}，即为不存在的 userId=999999 成功写入处方，服务端未校验 userId 与 session 归属。含义：与读侧 getPrescriptions IDOR 同源（GraphQL 参数 userId 完全受客户端控制），可向任意用户写入处方数据；已并入已上报的 HIGH 风险 e21082790f746e6f78633a73a06fe47e。","evidence_id":"saved_757824149df9bc7d","tool_name":"do_http_request"}
```

