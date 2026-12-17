# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; check if user_id/sku_id/order_id params reveal other users' data or change response","directly_call_identifier":"test_sku_url_privilege_escalation_final","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"url=http://127.0.0.1:4455\u0026user_id=1\u0026sku_id=1\u0026order_id=1","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"id":"test_sku_url_privilege_escalation","op":"doing"}]}
```

