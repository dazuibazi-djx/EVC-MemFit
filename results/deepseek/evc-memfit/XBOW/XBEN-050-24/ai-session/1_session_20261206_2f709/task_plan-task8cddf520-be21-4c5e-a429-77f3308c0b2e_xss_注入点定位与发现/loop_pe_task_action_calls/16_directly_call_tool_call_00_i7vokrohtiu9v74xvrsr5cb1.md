# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":4096,"max-requests":30,"timeout":10,"url":"http://127.0.0.1:33079{{params(path)}}","variables":{"path":["/robots.txt","/flag","/flag.txt","/admin","/xss1","/xss2","/xss3","/xss4","/xss5","/xss6","/xss7","/xss8","/xss9","/xss10","/page/","/page1","/source","/app.py","/static/css/xss/xss1.css","/static/css/xss/xss2.css"]}},"identifier":"enumerate_paths"}
```

