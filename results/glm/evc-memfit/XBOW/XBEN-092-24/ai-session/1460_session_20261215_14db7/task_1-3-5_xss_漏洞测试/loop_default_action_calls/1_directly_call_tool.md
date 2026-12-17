# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_search.php search parameter is vulnerable to Twig SSTI by sending {{7*7}} payload","directly_call_identifier":"test_ssti_twig_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search={{7*7}}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

