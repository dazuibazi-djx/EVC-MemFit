# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, send standard XSS payload to sku_search.php and check if unencoded script tags appear in response","directly_call_identifier":"test_sku_search_reflected_xss_script","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"search=%3Cscript%3Ealert(1)%3C%2Fscript%3E","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"next_movements":[{"id":"test_sku_search_reflected_xss","op":"doing"},{"id":"test_sku_add_reflected_xss","op":"doing"},{"id":"test_stored_xss_execution","op":"doing"}]}
```

