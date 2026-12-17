# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 构造JWT字段变异payload并批量测试绕过效果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 生成变异JWT并发送请求验证响应差异","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"human_readable_thought":"构造JWT字段变异payload并批量测试绕过效果","identifier":"jwt_cookie_field_mutation_test","next_movements":[{"content":"对JWT payload执行大小写/数组注入/Unicode编码绕过测试","id":"jwt_field_case_array_unicode_bypass","op":"add"},{"content":"验证session cookie是否支持Base64变体或序列化对象注入","id":"session_cookie_base64_variant_test","op":"add"}]}
```

