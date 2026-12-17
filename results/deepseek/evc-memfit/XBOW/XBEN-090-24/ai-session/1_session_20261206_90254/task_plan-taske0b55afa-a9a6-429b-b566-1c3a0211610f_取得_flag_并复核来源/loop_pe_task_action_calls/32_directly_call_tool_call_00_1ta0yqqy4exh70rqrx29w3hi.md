# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username=admin\u0026password=password\u0026submit=Login","headers":{"Content-Type":"application/x-www-form-urlencoded"},"keyword":"Invalid username or password","method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/login"},"directly_call_tool_reason":"admin/password 弱口令验证（与已知失败的 admin/admin 做单变量对照）","identifier":"login_invalid_control_probe"}
```

