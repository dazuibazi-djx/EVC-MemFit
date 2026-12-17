# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 直接查询flag表或information_schema获取flag，绕过凭证提取的不确定性","directly_call_identifier":"direct_flag_table_query","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"next_movements":[{"id":"try_direct_flag_query","op":"doing"}]}
```

