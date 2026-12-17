# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用非法 JSON 的 search 参数触发服务端异常，检查 Werkzeug 调试器是否回显 traceback 与源码/局部变量","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"query { users(search: \\\"abc\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","max-body-size":8192,"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"identifier":"trigger_error_traceback"}
```

