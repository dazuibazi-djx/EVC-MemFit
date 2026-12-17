# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, send raw body with unencoded \u003cscript\u003ealert(1)\u003c/script\u003e to sku_search.php and verify response contains no unencoded script tags","directly_call_identifier":"test_sku_search_reflected_xss_final","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"search=\u003cscript\u003ealert(1)\u003c/script\u003e","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

