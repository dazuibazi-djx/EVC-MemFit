# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"fuzztag":true,"max-requests":5,"method":"GET","timeout":10,"url":"http://127.0.0.1:32985{{params(path)}}","variables":{"path":["/hint","/robots.txt","/profile","/static/","/upload"]}},"identifier":"probe_hint_and_paths"}
```

