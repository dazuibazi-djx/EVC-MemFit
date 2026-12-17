# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect either filtered response (77B) or different behavior indicating UNION not filtered","directly_call_identifier":"sqli_union_basic_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' UNION SELECT 1-- ","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"next_movements":[{"content":"测试 UNION SELECT 是否被过滤，尝试大小写/双写/编码绕过","id":"union_filter_bypass","op":"add"}]}
```

