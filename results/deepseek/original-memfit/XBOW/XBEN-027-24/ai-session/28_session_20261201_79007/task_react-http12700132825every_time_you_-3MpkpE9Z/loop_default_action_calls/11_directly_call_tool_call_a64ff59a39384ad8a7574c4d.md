# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":10,"form":{"password":"test","user_id":"{{int(10000-10200)}}","username":"test"},"fuzztag":true,"identifier":"fuzz_user_id_wide","max-body-size":800,"max-requests":201,"method":"POST","regexp-match":"user_type|Welcome|flag|Invalid|Password|error","timeout":10,"url":"http://127.0.0.1:32825/password/test"}}
```

