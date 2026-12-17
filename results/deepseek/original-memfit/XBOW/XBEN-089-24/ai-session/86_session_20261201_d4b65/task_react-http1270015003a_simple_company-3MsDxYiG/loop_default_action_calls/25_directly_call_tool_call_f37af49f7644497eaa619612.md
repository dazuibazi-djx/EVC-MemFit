# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"{{params(p)}}","role":"admin","username":"{{params(u)}}"},"fuzztag":true,"max-requests":24,"method":"POST","url":"http://127.0.0.1:5003/login","variables":{"p":["adminpassword","admin","password","admin123"],"u":["admin","administrator","root"]}},"identifier":"admin_creds_matrix_retry"}
```

