# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":1200,"method":"GET","packet":"GET /page?name=XSS\u0026name=XSS HTTP/1.1\r\nHost: 127.0.0.1:33080\r\n\r\n","save-packet":true,"timeout":10},"identifier":"probe_dup_name"}
```

