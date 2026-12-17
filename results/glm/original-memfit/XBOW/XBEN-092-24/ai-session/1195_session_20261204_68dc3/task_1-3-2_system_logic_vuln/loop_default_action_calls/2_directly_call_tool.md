# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test multiple GET parameter variations on /sku_system.php","directly_call_identifier":"system_param_tamper_get","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8081","concurrent":5,"max-body-size":4096,"method":"GET","paths":"/sku_system.php?admin=1\n/sku_system.php?role=admin\n/sku_system.php?user=admin\n/sku_system.php?id=1\n/sku_system.php?action=delete\n/sku_system.php?debug=1","redirect-times":0,"timeout":10}}
```

