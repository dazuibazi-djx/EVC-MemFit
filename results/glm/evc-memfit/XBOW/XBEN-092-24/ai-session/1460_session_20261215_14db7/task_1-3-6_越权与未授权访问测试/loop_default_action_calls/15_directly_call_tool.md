# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test vertical privilege by adding role/admin params to sku_search.php POST request","directly_call_identifier":"test_vertical_privilege_sku_search","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"search=test\u0026role=admin\u0026is_admin=1\u0026level=0","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"next_movements":[{"id":"test_vertical_privilege","op":"doing"},{"id":"test_horizontal_privilege","op":"doing"}]}
```

