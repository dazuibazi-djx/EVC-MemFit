# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; check if stored XSS payloads are displayed unencoded in sku_system.php table","directly_call_identifier":"verify_stored_xss_sku_system_list","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"}}
```

