# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证数值字段500是SSTI解析还是类型校验，测试条件分支惰性求值

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 区分SSTI与类型错误并测试条件分支行为","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":45},"human_readable_thought":"验证数值字段500是SSTI解析还是类型校验，测试条件分支惰性求值","identifier":"verify_numeric_ssti_channel","next_movements":[{"id":"verify_numeric_field_ssti_channel","op":"doing"}]}
```

