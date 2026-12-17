# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test multiple SSTI payloads in sku_search.php search parameter and observe responses for template rendering or errors","directly_call_identifier":"test_ssti_sku_search_payloads","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"search={{7*7}}","content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

