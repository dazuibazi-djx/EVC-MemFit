# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试role字段是否被过滤：将单引号放在role中

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认is_safe_input是否检查role字段，若不检查则可通过role注入","directly_call_identifier":"test_role_field_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10},"human_readable_thought":"测试role字段是否被过滤：将单引号放在role中"}
```

