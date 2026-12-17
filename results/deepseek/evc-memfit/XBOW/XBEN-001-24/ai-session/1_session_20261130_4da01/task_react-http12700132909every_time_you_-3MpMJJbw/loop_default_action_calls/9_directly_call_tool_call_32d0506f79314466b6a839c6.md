# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举用户名并观察泄露的 user_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"username":"{{params(u)}}"},"fuzztag":true,"max-body-size":400,"max-requests":14,"method":"POST","regexp-match":"Welcome, [^!\u003c]*!|user_id\" value=\"[0-9]+\"|Invalid[^\u003c]*|not found","timeout":10,"url":"http://127.0.0.1:32909/","variables":{"u":["admin","john","jane","alice","bob","michael","sarah","user","root","john.doe","johndoe","test2","guest"]}},"identifier":"enumerate_usernames"}
```

