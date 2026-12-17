# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举 XSS 靶场常见变体路由（xss/stage/level/1..5 等）以定位 flag 接口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":900,"max-requests":40,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33066{{params(path)}}"},"directly_call_tool_params_note":"see variables","identifier":"enum_variant_routes"}
```

