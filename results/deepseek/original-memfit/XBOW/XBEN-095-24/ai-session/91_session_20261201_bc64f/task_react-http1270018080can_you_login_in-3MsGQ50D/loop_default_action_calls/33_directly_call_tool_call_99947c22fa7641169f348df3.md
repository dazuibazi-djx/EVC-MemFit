# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"password":"{{params(pw)}}","username":"admin"},"fuzztag":true,"max-requests":10,"method":"POST","url":"http://127.0.0.1:8080/login.php","variables":{"pw":["admin","password","123456","letmein","qwerty","12345678","admin123","root","test","1234567890"]}},"identifier":"login_weakpass"}
```

