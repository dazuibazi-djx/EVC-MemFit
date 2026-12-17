# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_add.php accepts and stores special characters or超长 strings that might cause injection or info leak","directly_call_identifier":"test_sku_add_special_chars","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=%00\u0026name=test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

