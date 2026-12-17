# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"https":"no","keyword":"flag","max-requests":8,"packet":"{{params::row(m)}} /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32770\r\nUser-Agent: Mozilla/5.0\r\nX-UserId: 10032\r\n\r\n","variables":{"m":["GET","POST","OPTIONS","HEAD","PUT","PATCH","DELETE","TRACE"]}},"identifier":"http_methods_dashboard"}
```

