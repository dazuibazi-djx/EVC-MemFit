# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 直接请求localhost:32834验证本地访问是否放行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if 200 and password reset success","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"password","method":"GET","query-params":"username=admin\u0026newpassword=AdminNewPass123!","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://localhost:32834/reset_password"},"human_readable_thought":"直接请求localhost:32834验证本地访问是否放行","identifier":"reset_pwd_localhost_direct","next_movements":[{"id":"reset_pwd_direct_localhost","op":"doing"},{"id":"reset_pwd_raw_packet_test","op":"done"}]}
```

