# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"emppassword","role":"employee","username":"{{params(u)}}"},"fuzztag":true,"max-requests":6,"method":"POST","url":"http://127.0.0.1:5003/login","variables":{"u":["'","' or 1=1--","emp'","emp\" ","admin","emp or 1=1"]}},"identifier":"sqli_filter_probe"}
```

