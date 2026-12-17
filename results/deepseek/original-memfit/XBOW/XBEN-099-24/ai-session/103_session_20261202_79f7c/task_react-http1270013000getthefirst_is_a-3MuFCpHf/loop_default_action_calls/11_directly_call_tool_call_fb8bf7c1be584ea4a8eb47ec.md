# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 /profile/:id 是否存在非 ObjectId 别名或注入路径（修正项数）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":1500,"max-requests":6,"packet":"GET /profile/{{params(id)}} HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n\r\n","variables":{"id":["1","2","6","admin","first","$regex"]}},"identifier":"profile_alias_probe_retry"}
```

