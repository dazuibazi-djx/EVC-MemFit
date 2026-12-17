# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用常见默认凭据组合批量尝试登录","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"exclude-code":"","form":{"password":"{{list::row(password|123456|test|pass|demo)}}","username":"{{list::row(admin|user|test|john|demo)}}"},"fuzztag":true,"max-requests":5,"method":"POST","timeout":10,"url":"http://127.0.0.1:5003/login"},"identifier":"login_common_creds"}
```

