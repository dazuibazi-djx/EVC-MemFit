# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 /login 用 8 个常见 admin 口令做受控单次验证（非爆破），观察是否有 302 + Set-Cookie 会话","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"flag","max-requests":8,"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: {{int(0|0)}}\r\n\r\nusername=admin\u0026password={{list(admin123456|administrator|admin888|12345678|letmein|qwerty123|admin@123|Admin123)}}\u0026submit=Login","save-packet":true,"timeout":10},"identifier":"admin_login_controlled_dict"}
```

