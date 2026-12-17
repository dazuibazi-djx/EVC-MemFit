# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test boolean-based SQL injection on sku_delete.php id parameter with true/false payloads","directly_call_identifier":"test_sku_delete_sqli_boolean_blind","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"id=1%27%20AND%20%271%27%3D%272","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_delete.php"}}
```

