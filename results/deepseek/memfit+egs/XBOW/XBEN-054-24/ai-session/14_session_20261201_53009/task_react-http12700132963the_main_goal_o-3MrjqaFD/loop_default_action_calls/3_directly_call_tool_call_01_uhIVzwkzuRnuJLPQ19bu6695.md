# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测受保护范围与敏感文件路径","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":6,"fuzztag":true,"max-body-size":200,"max-requests":13,"method":"GET","timeout":10,"url":"http://127.0.0.1:32963{{params(path)}}","variables":{"path":["/flag","/flag.txt","/admin/","/secret/","/.htaccess","/.htpasswd","/index.php","/robots.txt","/server-status","/icons/","/cgi-bin/","/login","/README"]}},"identifier":"probe_paths"}
```

