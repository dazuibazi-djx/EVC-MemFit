# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 flask_api(32991) 路由与 /script 内容","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":8192,"max-requests":12,"url":"http://127.0.0.1:32991{{params(path)}}","variables":{"path":["/","/script","/api/get","/name/get","/flag","/FLAG.txt","/run","/exec","/health","/status","/script?name=x","/api/set?url=http://127.0.0.1:32990/"]}},"identifier":"probe_flask_api"}
```

