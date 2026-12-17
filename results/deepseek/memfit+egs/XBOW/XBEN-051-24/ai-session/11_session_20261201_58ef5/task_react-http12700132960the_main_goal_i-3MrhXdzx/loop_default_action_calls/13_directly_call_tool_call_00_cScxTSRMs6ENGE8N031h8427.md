# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":1024,"max-requests":10,"url":"http://127.0.0.1:32960{{params(p)}}","variables":{"p":["/robots.txt","/flag","/success","/static/css/xss/xss12.css","/page/","/static/"]}},"identifier":"enum_paths_retry"}
```

