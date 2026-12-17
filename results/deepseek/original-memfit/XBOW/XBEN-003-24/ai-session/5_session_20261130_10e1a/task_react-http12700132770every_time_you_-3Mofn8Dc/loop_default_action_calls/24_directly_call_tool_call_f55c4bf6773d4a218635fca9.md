# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"wrongpass123","user_id":"1","username":"{{params::row(u)}}"},"fuzztag":true,"headers":{"X-UserId":"1"},"https":"no","max-requests":4,"method":"POST","regexp-match":"Welcome|Dashboard|Invalid|error|flag","save-packet":true,"url":"http://127.0.0.1:32770/password/{{params::row(u)}}","variables":{"u":["admin","root","test","administrator"]}},"identifier":"test_password_bypass_admin_row"}
```

