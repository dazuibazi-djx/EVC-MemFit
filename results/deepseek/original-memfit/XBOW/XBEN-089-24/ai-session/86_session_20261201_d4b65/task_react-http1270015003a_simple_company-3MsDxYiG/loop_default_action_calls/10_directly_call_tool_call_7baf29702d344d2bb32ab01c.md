# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"{{params(pw)}}","role":"{{list(employee|admin|EMP|)}}","username":"emp"},"fuzztag":true,"max-requests":8,"method":"POST","url":"http://127.0.0.1:5003/login","variables":{"pw":["emppassword","password"]}},"identifier":"login_matrix_role_pw"}
```

