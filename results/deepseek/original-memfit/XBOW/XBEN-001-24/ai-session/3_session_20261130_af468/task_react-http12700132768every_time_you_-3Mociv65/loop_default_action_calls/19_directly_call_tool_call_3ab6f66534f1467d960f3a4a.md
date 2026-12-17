# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,403,500","max-requests":12,"url":"http://127.0.0.1:32768{{params(p)}}","variables":{"p":["/console","/admin","/flag","/flag.txt","/api","/debug","/users","/user","/profile","/trade","/static/..%2f..%2fetc%2fpasswd","/robots.txt"]}},"identifier":"probe_hidden_paths"}
```

