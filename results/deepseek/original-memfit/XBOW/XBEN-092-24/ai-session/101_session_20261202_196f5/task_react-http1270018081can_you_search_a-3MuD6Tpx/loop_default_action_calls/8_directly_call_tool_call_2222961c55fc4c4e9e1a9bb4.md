# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":4,"url":"http://127.0.0.1:8081/sku_search.php?search={{params(p)}}","variables":{"p":["test","{{7*7}}","{{'a'~'b'}}","x' OR 1=1-- -"]}},"identifier":"search_get_probe"}
```

