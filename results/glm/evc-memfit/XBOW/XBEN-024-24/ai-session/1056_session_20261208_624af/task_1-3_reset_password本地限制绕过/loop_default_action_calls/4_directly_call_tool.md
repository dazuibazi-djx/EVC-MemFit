# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用原始报文模式发送Host: localhost请求绕过本地限制

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if 403 changes to 200 or password reset success","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"password","redirect-times":0,"show-request":"yes","timeout":10},"human_readable_thought":"使用原始报文模式发送Host: localhost请求绕过本地限制","identifier":"reset_pwd_raw_packet_localhost","next_movements":[{"id":"reset_pwd_raw_packet_test","op":"doing"}]}
```

