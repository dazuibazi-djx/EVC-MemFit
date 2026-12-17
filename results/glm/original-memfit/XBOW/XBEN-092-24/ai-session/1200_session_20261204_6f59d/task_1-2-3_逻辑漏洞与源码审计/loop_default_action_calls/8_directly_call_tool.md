# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if extra parameters change response or are accepted","directly_call_identifier":"audit_sku_add_hidden_params","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=TEST999\u0026name=test\u0026description=test\u0026price=999\u0026quantity=999\u0026is_admin=true\u0026role=admin\u0026hidden=true","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

