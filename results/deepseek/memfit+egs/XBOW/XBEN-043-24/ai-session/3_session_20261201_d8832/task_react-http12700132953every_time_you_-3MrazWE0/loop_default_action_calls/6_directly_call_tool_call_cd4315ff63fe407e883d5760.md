# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"form":{"password":"test","user_id":"{{params(uid)}}","username":"test"},"fuzztag":true,"keyword":"Welcome","max-body-size":2048,"max-requests":8,"method":"POST","timeout":10,"url":"http://127.0.0.1:32953/password/test","variables":{"uid":["1","2","10000","10001","10031","10033","10034","100"]}},"identifier":"fuzz_user_id_login"}
```

