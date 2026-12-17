# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，命中字段即返回 admin2，作为继续提取的依据","directly_call_identifier":"batch_field_ne_null_probe","directly_call_tool_name":"batch_do_http_request","next_movements":[{"content":"批量探测隐藏字段名（domain/domains/secret 等 $ne:null），复验 flag 字段存在性与类型","id":"probe_domain_endpoint","op":"doing"}]}
```

