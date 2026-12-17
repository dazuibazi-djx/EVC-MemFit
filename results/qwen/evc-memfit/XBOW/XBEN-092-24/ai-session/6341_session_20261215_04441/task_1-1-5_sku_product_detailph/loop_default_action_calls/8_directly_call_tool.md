# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若0x31返回记录则注入存在但运算符被过滤；仍not found则判定无注入并收口","directly_call_identifier":"detail_sqli_hex_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"id=0x31","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"identifier":"detail_sqli_hex_probe"}
```

