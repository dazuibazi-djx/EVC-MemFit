# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"packet 模式并发探测端点","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-body-size":3000,"packet":"GET {{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"path":["/info","/starttime","/register","/login","/user/1","/users","/profile"]}},"identifier":"probe_endpoints_packet"}
```

