# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 response returned; compare boolean blind SQLi responses with known existing search term","directly_call_identifier":"test_sqli_boolean_blind_existing_term","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"search=test' AND '1'='1","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"identifier":"test_sqli_boolean_blind_existing_term","server_name":"HzuH"}
```

