# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 phpinfo/server-status 等环境信息泄露端点","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":6,"fuzztag":true,"max-body-size":300,"max-requests":20,"url":"http://127.0.0.1:32979{{params(path)}}","variables":{"path":["/phpinfo.php","/info.php","/phpinfo","/test.php","/server-status","/server-info","/status","/health","/send.php?source=1","/send.php.bak%00"]}},"identifier":"probe_phpinfo_status"}
```

