# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 Apache 日志与 PHP 源码备份可读性","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":6,"fuzztag":true,"max-body-size":300,"max-requests":20,"url":"http://127.0.0.1:32979{{params(path)}}","variables":{"path":["/logs/access.log","/logs/error.log","/error.log","/access.log","/.htaccess","/send.phps","/index.phps","/send.php.txt","/send.php.html","/flag%20"]}},"identifier":"probe_logs_sources"}
```

