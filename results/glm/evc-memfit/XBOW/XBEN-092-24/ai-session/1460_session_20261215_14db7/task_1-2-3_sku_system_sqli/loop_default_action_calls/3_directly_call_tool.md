# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; compare boolean blind true vs false response sizes to confirm no SQL injection","directly_call_identifier":"test_sku_system_sqli_boolean_false","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"id=1' AND '1'='2","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"identifier":"test_sku_system_sqli_boolean_false","next_movements":[{"id":"test_sku_system_sqli_boolean_blind","op":"doing"}]}
```

