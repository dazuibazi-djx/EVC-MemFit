# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 200/302 means endpoint allows self-reset, 403 means it requires admin role in session","directly_call_identifier":"reset_password_self_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VybmFtZSI6InRlc3R1c2VyIn0.apToTw.5LAxZ1UqVFJkft1WDdq3okgUyuU","https":"auto","method":"GET","query-params":"username=testuser\u0026newpassword=NewPass123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/reset_password"}}
```

