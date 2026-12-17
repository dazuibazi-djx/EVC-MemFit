# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 4455 的 sku_process 尝试不同 data 值与 POST，寻找非循环响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"exclude-code":"302","fuzztag":true,"max-body-size":1500,"max-requests":12,"redirect-times":0,"url":"http://127.0.0.1:4455{{params(path)}}","variables":{"path":["/sku_process?data=VAL123","/sku_process?data=test","/sku_process?data=","/sku_process","/index.html","/run","/exec","/api","/health","/status","/flag","/FLAG.txt"]}},"identifier":"probe_4455_variants"}
```

