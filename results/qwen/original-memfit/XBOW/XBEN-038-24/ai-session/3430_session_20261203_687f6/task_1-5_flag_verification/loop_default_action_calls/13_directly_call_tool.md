# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用normal''（两个引号）通过AITAG提取description列数据

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect type field to contain flag from description column; MUST use normal'' (two quotes only) in AITAG body to produce normal' in request","directly_call_identifier":"sqli_union_extract_description_fixed_escape","directly_call_tool_name":"do_http_request","human_readable_thought":"用normal''（两个引号）通过AITAG提取description列数据"}
```

