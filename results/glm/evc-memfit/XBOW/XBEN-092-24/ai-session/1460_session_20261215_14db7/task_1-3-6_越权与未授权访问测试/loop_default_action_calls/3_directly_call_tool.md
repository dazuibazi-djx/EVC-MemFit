# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test multiple SSTI payloads in sku_add.php and observe responses for template rendering or errors","directly_call_identifier":"test_ssti_sku_add_payloads","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"sku={{7*7}}\u0026name=test\u0026description=test","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

