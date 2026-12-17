# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 验证URL路径注入是否触发SSTI渲染","directly_call_identifier":"test_profile_url_path_ssti","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"next_movements":[{"id":"test_numeric_field_expression_eval","op":"done"},{"content":"测试/profile/URL路径注入：访问/profile/{{7*7}}等变体，检查响应是否包含49或触发差异化反馈","id":"test_url_path_injection","op":"add"}]}
```

