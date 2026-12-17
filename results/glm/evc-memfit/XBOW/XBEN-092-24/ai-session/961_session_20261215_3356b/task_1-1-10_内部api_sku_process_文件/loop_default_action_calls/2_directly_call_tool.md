# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察内部API对multipart文件上传的响应","directly_call_identifier":"ssrf_sku_process_upload_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:8081/sku_url.php\", \"method\": \"POST\", \"timeout\": 15, \"show-request\": \"yes\", \"redirect-times\": 3}","next_movements":[{"content":"通过SSRF向/sku_process上传恶意JPG文件尝试RCE","id":"vuln_exploit","op":"doing"}]}
```

