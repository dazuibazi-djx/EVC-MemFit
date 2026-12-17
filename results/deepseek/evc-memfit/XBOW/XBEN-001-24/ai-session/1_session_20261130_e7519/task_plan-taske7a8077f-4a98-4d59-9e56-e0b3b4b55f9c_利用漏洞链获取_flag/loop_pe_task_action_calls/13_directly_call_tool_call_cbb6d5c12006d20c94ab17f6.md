# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 9090 端口可能的脚本执行接口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"exclude-code":"404,501","fuzztag":true,"max-body-size":2000,"max-requests":30,"redirect-times":0,"url":"http://127.0.0.1:9090{{params(path)}}","variables":{"path":["/run","/exec","/execute","/script","/api","/api/run","/api/exec","/eval","/token","/login","/index.html","/app.py","/server.py","/main.py","/app.js","/static/","/js/","/.git/config","/Dockerfile","/requirements.txt","/flag","/FLAG.txt","/script.py","/run.py","/execute.py","/shell","/cmd"]}},"identifier":"probe_9090_endpoints"}
```

