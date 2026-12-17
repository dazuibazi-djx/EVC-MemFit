# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 37195 服务常见路径，确认是否与 flag 相关","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":800,"max-requests":8,"redirect-times":0,"url":"http://127.0.0.1:37195{{params(path)}}","variables":{"path":["/","/token","/api","/api/token","/connection","/ws","/health","/status"]}},"identifier":"probe_37195"}
```

