# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 200 JSON with userID on success, then access /add_prescription with session","directly_call_identifier":"post_login_try_credentials","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"admin\",\"password\":\"admin\"}","content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"}}
```

