# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if batch id parameter triggers multiple deletions or error","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"id=1\u0026id=2\u0026id=3","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_delete.php"},"identifier":"audit_sku_system_batch_delete","next_movements":[{"id":"audit_sku_system_logic_continue","op":"doing"}]}
```

