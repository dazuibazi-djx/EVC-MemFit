# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 恒真返回记录则注入确认；仍not found则判定过滤/类型转换并切换注释或无空格变体","directly_call_identifier":"detail_sqli_numeric_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"id=1/**/OR/**/1=1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"next_movements":[{"id":"detail_sqli_numeric_probe","op":"doing"}],"server_name":""}
```

