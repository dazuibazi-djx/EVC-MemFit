# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":10,"fuzztag":true,"identifier":"enum_paths","max-body-size":200,"max-requests":40,"method":"GET","regexp-match":"HTTP/1.1 ([0-9]+)","timeout":10,"url":"http://127.0.0.1:32825{{params(p)}}","variables":{"p":["/profile","/transactions","/balance","/transfer","/users","/api","/api/users","/flag","/debug","/console","/secret","/config","/source","/app.py","/static/","/robots.txt","/.git/HEAD","/admin_panel","/account","/history","/portfolio","/settings","/reset","/register","/signup","/info","/status","/health","/backup","/db"]}}}
```

