# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"尝试 admin 常见弱口令","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"{{list::row(admin|admin|admin123|password|123456)}}","username":"admin"},"fuzztag":true,"max-body-size":512,"max-requests":5,"method":"POST","redirect-times":0,"url":"http://127.0.0.1:32881/login"},"identifier":"admin_weak_password"}
```

