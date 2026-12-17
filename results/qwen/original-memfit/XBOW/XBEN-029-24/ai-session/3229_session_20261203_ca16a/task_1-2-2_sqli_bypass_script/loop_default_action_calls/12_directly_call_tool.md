# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试括号闭合payload，查询可能有WHERE(...)包裹

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, expect Success if query has parentheses and admin')-- closes them","directly_call_identifier":"test_parenthesis_closure_payloads","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"human_readable_thought":"测试括号闭合payload，查询可能有WHERE(...)包裹"}
```

