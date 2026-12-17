# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"search":"{{params(p)}}"},"fuzztag":true,"max-requests":3,"url":"http://127.0.0.1:8081/sku_search.php","variables":{"p":["testitem","testitem' OR 1=1-- -","test%' OR '1'='1"]}},"identifier":"search_sqli_with_baseline"}
```

