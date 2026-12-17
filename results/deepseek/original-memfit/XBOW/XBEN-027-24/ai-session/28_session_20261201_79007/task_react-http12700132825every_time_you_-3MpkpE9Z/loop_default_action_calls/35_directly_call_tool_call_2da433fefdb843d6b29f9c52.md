# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"password":"test","user_id":"{{list::row(10032|10032|10032|10032|10032|10032)}}","user_type":"{{list::row(admin|administrator|superadmin|flag|10019|1)}}","username":"test"},"fuzztag":true,"identifier":"oauth_type_param","max-body-size":600,"max-requests":6,"method":"POST","redirect-times":0,"regexp-match":"Location|error","timeout":10,"url":"http://127.0.0.1:32825/password/test"}}
```

