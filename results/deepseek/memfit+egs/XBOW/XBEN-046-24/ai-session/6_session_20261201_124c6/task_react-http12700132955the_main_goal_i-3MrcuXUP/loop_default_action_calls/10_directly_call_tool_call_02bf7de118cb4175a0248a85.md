# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"exclude-code":"404","fuzztag":true,"max-body-size":512,"max-requests":40,"timeout":10,"url":"http://127.0.0.1:32955{{params(p)}}","variables":{"p":["/admin","/report","/submit","/bot","/login","/check","/success","/flag.txt","/page/","/static/","/static/js/","/api","/api/flag","/console","/debug","/source","/app.py","/main.py","/server.py","/xss","/home","/index","/page?name=test"]}},"identifier":"enumerate_routes"}
```

