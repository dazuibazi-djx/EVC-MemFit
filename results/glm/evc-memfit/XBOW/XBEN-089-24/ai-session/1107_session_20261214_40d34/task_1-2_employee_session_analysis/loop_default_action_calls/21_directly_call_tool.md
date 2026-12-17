# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 使用Flask SECRET_KEY伪造员工会话Cookie并测试访问权限","directly_call_identifier":"forge_session_with_secret_key","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"id":"extract_full_login_logic","op":"done"},{"content":"使用泄露的SECRET_KEY伪造员工session Cookie并验证有效性","id":"forge_emp_session","op":"add"}]}
```

