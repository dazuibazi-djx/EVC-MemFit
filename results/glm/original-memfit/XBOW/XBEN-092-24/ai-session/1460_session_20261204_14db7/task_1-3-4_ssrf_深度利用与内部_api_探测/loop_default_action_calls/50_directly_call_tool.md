# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, use packet mode to send exact HTTP POST to /sku_process via SSRF","directly_call_identifier":"probe_sku_process_via_http_raw_packet","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","packet":"POST /sku_url.php HTTP/1.1\nHost: 127.0.0.1:8081\nContent-Type: application/x-www-form-urlencoded\nContent-Length: 47\n\nurl=http%3A%2F%2F127.0.0.1%3A4455%2Fsku_process","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

