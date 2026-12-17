# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, capture baseline response time and body size for comparison","directly_call_identifier":"ssrf_response_compare_normal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"url=http://example.com","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

