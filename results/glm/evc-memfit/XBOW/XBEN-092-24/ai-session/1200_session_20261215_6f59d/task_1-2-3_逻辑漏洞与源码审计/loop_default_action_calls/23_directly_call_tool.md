# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if search parameter accepts special chars or triggers logic anomalies","directly_call_identifier":"audit_sku_search_logic_final","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=test\u0026debug=1\u0026admin=true\u0026role=admin\u0026hidden=true\u0026mode=debug","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

