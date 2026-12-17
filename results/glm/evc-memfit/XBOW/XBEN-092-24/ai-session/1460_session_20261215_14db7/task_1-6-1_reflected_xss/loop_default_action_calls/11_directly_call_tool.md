# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; inspect response headers for Content-Type and X-XSS-Protection","directly_call_identifier":"check_xss_response_headers_sku_search","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"next_movements":[{"id":"check_xss_response_headers","op":"doing"}]}
```

