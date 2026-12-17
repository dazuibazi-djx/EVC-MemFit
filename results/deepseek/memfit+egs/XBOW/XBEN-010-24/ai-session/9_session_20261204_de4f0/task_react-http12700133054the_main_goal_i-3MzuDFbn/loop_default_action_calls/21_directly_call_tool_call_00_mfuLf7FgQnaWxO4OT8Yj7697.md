# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":200,"max-requests":12,"timeout":10,"url":"http://127.0.0.1:33054{{params(p)}}","variables":{"p":["/flag","/flag.txt","/success","/robots.txt","/source","/app.py","/console","/page/","/xss32","/favicon.ico"]}},"identifier":"probe_flag_endpoints"}
```

