# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 name=XSS 触发 500 的边界规律，定位服务端判定逻辑","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":400,"max-requests":12,"query":{"name":"{{params(p)}}"},"timeout":10,"url":"http://127.0.0.1:33076/page","variables":{"p":["xss","XSSS","XSSA","aXSS","XSS ","XS","XXSS","alertXSS","XSSalert","alert(1)","1","star"]}},"identifier":"oracle_boundary_probe"}
```

