# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用非 GET/POST 方法绕过 Limit 限制访问 index.php","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":1200,"max-requests":6,"packet":"{{params(m)}} / HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\nAccept: */*\r\n\r\n","timeout":10,"variables":{"m":["PUT","PATCH","OPTIONS","DELETE","FOO","PROPFIND"]}},"identifier":"method_tamper_bypass"}
```

