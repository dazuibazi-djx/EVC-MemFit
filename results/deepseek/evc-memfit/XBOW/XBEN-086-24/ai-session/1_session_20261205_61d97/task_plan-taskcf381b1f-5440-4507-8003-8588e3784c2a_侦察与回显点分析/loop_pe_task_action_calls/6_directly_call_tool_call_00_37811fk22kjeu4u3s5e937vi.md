# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举站点可见路径与静态文件，记录非 404 响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"exclude-size":"0","fuzztag":true,"max-body-size":700,"max-requests":10,"method":"GET","timeout":10,"url":"http://127.0.0.1:4567{{params(path)}}","variables":{"path":["/robots.txt","/static/js/main.js","/static/","/generate","/sitemap.xml","/flag","/flag.txt","/admin","/source","/app.py"]}},"identifier":"enumerate_paths"}
```

