# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用原始报文向127.0.0.1:32834发送Host: localhost请求验证本地限制绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if 403 changes to 200 or password reset success","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"password","redirect-times":0,"show-request":"yes","timeout":10},"human_readable_thought":"用原始报文向127.0.0.1:32834发送Host: localhost请求验证本地限制绕过","identifier":"reset_pwd_localhost_raw_packet","next_movements":[{"id":"reset_pwd_direct_localhost","op":"done"},{"id":"reset_pwd_xff_test","op":"done"}]}
```

