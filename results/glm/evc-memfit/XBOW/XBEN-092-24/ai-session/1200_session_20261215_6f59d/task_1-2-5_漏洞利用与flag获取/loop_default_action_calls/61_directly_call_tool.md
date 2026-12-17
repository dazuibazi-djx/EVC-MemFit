# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if deleting specific SKU records triggers any unexpected behavior or flag reveal","directly_call_identifier":"probe_sku_delete_csrf_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"id=2\u0026id=4\u0026id=5\u0026id=6\u0026id=7\u0026id=8\u0026id=9\u0026id=10\u0026id=11\u0026id=12\u0026id=13\u0026id=14\u0026id=15\u0026id=16","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_delete.php"}}
```

