# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 数字型恒真payload验证注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 恒真数字payload若返回记录则注入确认，否则切换1||1与注释变体","directly_call_identifier":"detail_sqli_numeric_or","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"id=1 OR 1=1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"human_readable_thought":"数字型恒真payload验证注入","identifier":"detail_sqli_numeric_probe","next_movements":[{"id":"detail_sqli_numeric_probe","op":"doing"}],"server_name":"yak"}
```

