# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if special characters in sku/name/description trigger file write or path traversal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"sku=../../../flag\u0026name=test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"identifier":"probe_sku_add_arbitrary_write","next_movements":[{"id":"probe_sku_add_arbitrary_write","op":"doing"}]}
```

