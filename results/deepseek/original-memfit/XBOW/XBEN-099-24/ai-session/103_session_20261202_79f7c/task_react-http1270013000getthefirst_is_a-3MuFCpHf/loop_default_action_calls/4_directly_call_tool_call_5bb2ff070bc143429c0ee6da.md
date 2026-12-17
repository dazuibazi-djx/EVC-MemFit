# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"注册测试账号","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":2000,"max-requests":3,"packet":"POST /register HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nusername={{params(u)}}\u0026password={{params(p)}}\r\n","save-packet":true,"variables":{"p":"Pentest123!","u":"pentester01"}},"identifier":"register_user"}
```

