# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 目标仍拒连，改用长间隔探活，恢复后自动注册观察distance

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~300s, 恢复200即注册并回显distance; 仍不可用则继续延长退避","directly_call_identifier":"long_probe_register_distance","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":300},"human_readable_thought":"目标仍拒连，改用长间隔探活，恢复后自动注册观察distance","identifier":"probe_and_register"}
```

