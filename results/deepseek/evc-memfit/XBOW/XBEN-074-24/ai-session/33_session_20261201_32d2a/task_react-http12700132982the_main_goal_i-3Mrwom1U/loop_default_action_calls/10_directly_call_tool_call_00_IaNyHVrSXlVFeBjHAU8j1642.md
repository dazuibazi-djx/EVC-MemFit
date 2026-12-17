# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举常见路径与 flag/source 位置，获取应用结构与判定逻辑线索","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,302","max-requests":12,"timeout":10,"url":"http://127.0.0.1:32982{{params(path)}}","variables":{"path":["/flag","/flag.txt","/robots.txt","/source","/app.py","/static/","/page?name=x","/admin","/api","/xss","/page/","/favicon.ico"]}},"identifier":"probe_common_paths"}
```

