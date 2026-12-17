# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"packet":"POST /page?name=alert(%22XSS%22) HTTP/1.1\r\nHost: 127.0.0.1:33054\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 7\r\n\r\nname=..","save-packet":true,"timeout":10},"identifier":"test_param_pollution"}
```

