# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取/login 500响应文件提取完整login函数源码

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 提取login函数完整逻辑用于凭证校验分析","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"human_readable_thought":"读取/login 500响应文件提取完整login函数源码","identifier":"extract_login_source_from_500","next_movements":[{"id":"emp_login_source_code_analysis","op":"doing"}]}
```

