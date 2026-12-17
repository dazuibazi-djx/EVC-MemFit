# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用构造的第一个用户 ObjectId 请求其档案","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":1000,"max-requests":3,"packet":"GET /profile/{{params(id)}} HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n","variables":{"id":["6b0fb8a502d7756e206b3bf9","6b0fb8a502d7756e206b3bf8","6b0fb8a502d7756e206b3bfa"]}},"identifier":"idfirst_profile"}
```

