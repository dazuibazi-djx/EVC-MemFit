# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"emppassword","role":"{{params(r)}}","username":"emp"},"fuzztag":true,"max-requests":6,"method":"POST","url":"http://127.0.0.1:5003/login","variables":{"r":["employee or 1=1","employee||1=1","employee OR 1","admin-- -","employee-- -","1=1"]}},"identifier":"role_injection_probe"}
```

