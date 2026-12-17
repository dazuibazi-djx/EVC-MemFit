# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量获取 script.js 与 API 端点响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":12,"url":"http://127.0.0.1:32990{{params(path)}}","variables":{"path":["/script.js","/api/get","/name/get","/api/set?url=http://flask_api:8081/script"]}},"identifier":"probe_endpoints_batch"}
```

