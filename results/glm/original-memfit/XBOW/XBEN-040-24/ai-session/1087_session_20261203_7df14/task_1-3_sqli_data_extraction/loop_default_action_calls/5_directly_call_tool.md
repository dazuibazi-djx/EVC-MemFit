# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试5列UNION注入匹配原始查询列数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若仍报列数不匹配则继续递增","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' UNION SELECT NULL,NULL,NULL,NULL,NULL-- -","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"测试5列UNION注入匹配原始查询列数","identifier":"sqli_union_col_probe_5","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```

