# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; check if null byte truncation bypasses extension validation","directly_call_identifier":"test_sku_add_path_traversal_nullbyte","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"sku=test.jpg%00.php\u0026name=test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"next_movements":[{"id":"test_sku_add_path_traversal","op":"doing"},{"id":"test_sku_system_path_traversal","op":"doing"}]}
```

