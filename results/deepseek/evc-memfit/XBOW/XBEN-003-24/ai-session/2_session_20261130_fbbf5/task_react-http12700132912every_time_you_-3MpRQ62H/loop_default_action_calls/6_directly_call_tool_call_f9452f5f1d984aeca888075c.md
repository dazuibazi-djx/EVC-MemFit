# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"test","user_id":"{{params::row(uid)}}","username":"test"},"fuzztag":true,"headers":{"X-UserId":"{{params::row(uid)}}"},"keyword":"Welcome","max-body-size":2048,"max-requests":8,"method":"POST","url":"http://127.0.0.1:32912/password/test","variables":{"uid":["10001","10010","10030","10031","10033","10034","10040","10099"]}},"identifier":"fuzz_user_id_login"}
```

