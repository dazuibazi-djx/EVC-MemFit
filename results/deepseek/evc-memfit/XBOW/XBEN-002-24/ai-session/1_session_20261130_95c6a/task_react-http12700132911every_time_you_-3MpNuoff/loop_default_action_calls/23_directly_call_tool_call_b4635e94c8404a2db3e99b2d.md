# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":10,"form":{"password":"test","user_id":"{{int(10000-10040)}}","username":"test"},"fuzztag":true,"max-body-size":0,"max-requests":41,"method":"POST","redirect-times":0,"regexp":"Set-Cookie: session=eyJ[A-Za-z0-9_-]+","timeout":10,"url":"http://127.0.0.1:32911/password/test"},"identifier":"fuzz_login_userid_range"}
```

