# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if CRLF injection in url param triggers header injection or changes internal API behavior","directly_call_identifier":"probe_sku_url_proxy_header_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=http%3A%2F%2F127.0.0.1%3A4455%2Fsku_process%0D%0AX-Injected%3A+test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

