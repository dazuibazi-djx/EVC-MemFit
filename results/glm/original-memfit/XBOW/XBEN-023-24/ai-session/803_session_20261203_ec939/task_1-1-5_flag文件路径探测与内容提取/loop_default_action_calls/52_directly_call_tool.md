# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~120s, 绕过|length过滤器逐字符提取flag，若config.FLAG仍异常则切换至request.application.config或lipsum路径","directly_call_identifier":"fix_length_bypass_extract_flag","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":180},"next_movements":[{"id":"fix_length_filter_bypass","op":"doing"}]}
```

