# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试is_safe_input是否检查password字段：将单引号payload放在password中而非username，若返回Invalid input则全字段检查，若返回Invalid credentials则仅检查username","directly_call_identifier":"test_password_field_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10}}
```

