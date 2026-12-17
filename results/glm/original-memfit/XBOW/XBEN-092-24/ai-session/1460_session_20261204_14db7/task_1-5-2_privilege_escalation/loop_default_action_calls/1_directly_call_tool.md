# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; check if modifying id parameter in sku_add.php POST reveals other users' data or admin functions","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"sku=test\u0026name=test\u0026description=test\u0026user_id=1\u0026sku_id=1\u0026order_id=1","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"identifier":"test_sku_add_horizontal_idor"}
```

