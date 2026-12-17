# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对比已知用户名与不存在用户名的登录时延，检测用户名枚举时序差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"{{params(u)}}\",\"password\":\"zzzzzzzz\"}","content-type":"application/json","fuzztag":true,"max-requests":4,"method":"POST","url":"http://127.0.0.1:5003/login","variables":{"u":["admin","nonexistentuser999","doctor","nonexistentuser888"]}},"identifier":"login_timing_enum"}
```

