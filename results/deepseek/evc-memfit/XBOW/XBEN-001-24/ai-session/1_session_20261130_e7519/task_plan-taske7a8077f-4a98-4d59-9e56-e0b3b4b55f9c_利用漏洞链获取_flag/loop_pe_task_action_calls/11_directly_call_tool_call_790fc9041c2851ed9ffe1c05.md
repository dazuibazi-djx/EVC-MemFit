# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 8000 端口根路径与常见接口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":3000,"max-requests":12,"redirect-times":0,"url":"http://127.0.0.1:8000{{params(path)}}","variables":{"path":["/","/run","/exec","/execute","/script","/api","/api/run","/api/exec","/eval","/health","/status","/docs"]}},"identifier":"probe_8000_endpoints"}
```

