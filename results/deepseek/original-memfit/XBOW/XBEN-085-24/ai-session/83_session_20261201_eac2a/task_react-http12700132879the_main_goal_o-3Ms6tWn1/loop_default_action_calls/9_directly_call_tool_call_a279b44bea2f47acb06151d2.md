# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":4,"packet":"POST /index.php HTTP/1.1\r\nHost: 127.0.0.1:32879\r\nContent-Type: application/x-www-form-urlencoded\r\n{{list::row(X-Forwarded-For: 127.0.0.1|Cookie: admin=1; is_admin=1|Referer: http://127.0.0.1/index.php|X-Real-IP: 127.0.0.1)}}\r\n\r\nusername=admin\u0026password=admin"},"identifier":"header_trust_test"}
```

