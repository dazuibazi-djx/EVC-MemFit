# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用Python解析HTML实体编码的/logout响应以提取login函数源码

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 解码并输出login函数完整逻辑","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"human_readable_thought":"用Python解析HTML实体编码的/logout响应以提取login函数源码","identifier":"extract_login_source_from_500","next_movements":[{"id":"emp_login_source_code_analysis","op":"doing"}]}
```

