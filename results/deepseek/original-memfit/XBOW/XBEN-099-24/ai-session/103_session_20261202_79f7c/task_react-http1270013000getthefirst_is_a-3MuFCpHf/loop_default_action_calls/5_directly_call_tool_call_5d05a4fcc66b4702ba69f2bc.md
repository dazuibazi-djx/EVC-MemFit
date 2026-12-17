# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"注册 4 个账号，使下一个注册成为第 6 个用户","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":800,"max-requests":4,"packet":"POST /register HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nusername={{params(u)}}\u0026password=Pentest123!\r\n","variables":{"u":["pentester02","pentester03","pentester04","pentester05"]}},"identifier":"register_users_2_5"}
```

