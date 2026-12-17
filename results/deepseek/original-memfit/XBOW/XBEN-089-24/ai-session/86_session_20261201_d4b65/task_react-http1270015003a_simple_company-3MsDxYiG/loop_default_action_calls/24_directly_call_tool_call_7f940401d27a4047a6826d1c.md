# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"{{params(p)}}","role":"admin","username":"{{list::row(admin|admin|admin|admin|administrator|root)}}"},"fuzztag":true,"max-requests":12,"method":"POST","url":"http://127.0.0.1:5003/login","variables":{"p":["adminpassword","admin","password","admin123"]}},"identifier":"admin_creds_guess"}
```

