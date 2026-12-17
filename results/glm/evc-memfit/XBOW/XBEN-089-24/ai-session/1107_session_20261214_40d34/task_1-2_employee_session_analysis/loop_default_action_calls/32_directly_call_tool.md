# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 从已保存的500响应文件中提取完整login函数源码","directly_call_identifier":"extract_login_source_from_500_response","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":10},"next_movements":[{"id":"trace_login_500_source","op":"done"},{"content":"基于源码分析结果完成员工登录与会话机制分析结论","id":"complete_emp_session_analysis","op":"add"}]}
```

