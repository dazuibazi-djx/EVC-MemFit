# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, delete remaining SKU records then check sku_system.php for any leaked info or debug data","directly_call_identifier":"csrf_delete_all_sku_and_check_system","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"id=17\u0026id=18\u0026id=19\u0026id=20\u0026id=21\u0026id=22\u0026id=23\u0026id=24\u0026id=25\u0026id=26\u0026id=27\u0026id=28\u0026id=29\u0026id=30","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_delete.php"}}
```

