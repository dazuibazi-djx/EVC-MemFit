# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"不跟随重定向，观察 302 与 Set-Cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":2000,"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nusername=pentester01\u0026password=Pentest123!\r\n","redirect-times":0,"save-packet":true},"identifier":"login_no_redirect"}
```

