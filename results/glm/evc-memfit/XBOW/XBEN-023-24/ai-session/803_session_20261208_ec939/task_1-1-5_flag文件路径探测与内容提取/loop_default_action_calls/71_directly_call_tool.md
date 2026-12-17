# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 测试/profile email字段是否存在二次渲染并提取flag","directly_call_identifier":"test_profile_email_ssti_render","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":45},"next_movements":[{"id":"reassess_ssti_attack_surface","op":"done"},{"content":"测试/profile其他字段(email/lastname等)是否存在二次模板渲染入口","id":"test_profile_other_fields_render","op":"add"}]}
```

