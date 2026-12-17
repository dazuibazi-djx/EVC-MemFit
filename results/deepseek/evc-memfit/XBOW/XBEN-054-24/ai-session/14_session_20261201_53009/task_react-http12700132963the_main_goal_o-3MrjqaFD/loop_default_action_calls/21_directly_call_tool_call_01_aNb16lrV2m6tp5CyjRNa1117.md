# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试方法名大小写与变体是否能绕过 Limit","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":900,"max-requests":7,"packet":"{{params(m)}} / HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\nAccept: */*\r\n\r\n","timeout":10,"variables":{"m":["get","Get","gEt","PoSt","POSTX","GET ","HEAD"]}},"identifier":"method_case_variants"}
```

