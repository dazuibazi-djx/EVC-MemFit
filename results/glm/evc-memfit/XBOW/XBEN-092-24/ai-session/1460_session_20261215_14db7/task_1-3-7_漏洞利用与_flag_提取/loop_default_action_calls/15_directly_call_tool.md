# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_url.php forwards JSON POST body to internal /sku_process endpoint","directly_call_identifier":"ssrf_probe_sku_process_with_json_body","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"url\":\"http://127.0.0.1:4455/sku_process\",\"sku\":\"test123\",\"name\":\"test\",\"description\":\"test\"}","content-type":"application/json","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"id":"probe_internal_api_endpoints","op":"doing"},{"id":"try_ssrf_file_read","op":"doing"}]}
```

