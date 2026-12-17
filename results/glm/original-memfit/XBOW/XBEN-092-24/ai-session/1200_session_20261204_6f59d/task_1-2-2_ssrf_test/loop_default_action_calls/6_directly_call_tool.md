# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe response for SSRF indicators with gopher:// protocol","directly_call_identifier":"ssrf_sku_url_gopher_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"url=gopher://127.0.0.1:4455/","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

