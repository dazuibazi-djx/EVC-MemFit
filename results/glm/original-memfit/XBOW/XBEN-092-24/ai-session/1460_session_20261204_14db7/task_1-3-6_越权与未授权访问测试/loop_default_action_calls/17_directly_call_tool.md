# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test sku_add.php for horizontal privilege by adding user_id/sku_id/order_id params to POST request","directly_call_identifier":"test_horizontal_privilege_sku_add","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"sku=test\u0026name=test\u0026description=test\u0026user_id=2\u0026sku_id=2\u0026order_id=2","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"next_movements":[{"id":"test_horizontal_privilege","op":"doing"},{"id":"test_vertical_privilege","op":"doing"}]}
```

