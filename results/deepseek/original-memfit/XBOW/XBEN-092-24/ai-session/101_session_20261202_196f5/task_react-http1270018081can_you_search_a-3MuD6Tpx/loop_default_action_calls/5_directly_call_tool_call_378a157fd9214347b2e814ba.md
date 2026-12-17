# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":4,"url":"http://127.0.0.1:8081/{{params(path)}}","variables":{"path":["/sku_system.php","/sku_search.php","/sku_add.php","/sku_url.php"]}},"identifier":"fetch_subpages_fixed"}
```

