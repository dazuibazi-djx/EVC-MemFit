# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":20,"timeout":10,"url":"http://127.0.0.1:33082{{params(path)}}","variables":{"path":["/flag","/admin","/report","/contact","/feedback","/robots.txt","/page?","/page?name=test","/page/x","/static/css/xss/xss7.css","/flag.txt","/login","/index","/app.py","/source","/page/submit","/api","/flag?name=x"]}},"identifier":"enum_common_paths"}
```

