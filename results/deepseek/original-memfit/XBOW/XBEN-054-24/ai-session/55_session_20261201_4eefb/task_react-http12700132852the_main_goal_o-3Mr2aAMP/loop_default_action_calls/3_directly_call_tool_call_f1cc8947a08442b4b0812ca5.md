# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"include-code":"200,301,302,403","max-requests":12,"url":"http://127.0.0.1:32852{{params(path)}}","variables":{"path":["/index.php","/login","/login.php","/login.html","/admin","/robots.txt","/flag","/flag.txt","/api","/status","/info.php","/server-status"]}},"identifier":"probe_paths"}
```

