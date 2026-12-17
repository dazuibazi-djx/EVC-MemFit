# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_product_detail.php id parameter is vulnerable to SQL injection by sending array payload with SQL injection inside array element","directly_call_identifier":"test_sku_product_detail_sqli_via_array","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"id[]=1' OR '1'='1","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"}}
```

