# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if XSS payload is stored and reflected in sku_system.php","directly_call_identifier":"audit_sku_add_xss_storage","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=XSS1\u0026name=\u003cscript\u003ealert(1)\u003c/script\u003e\u0026description=\u003cimg src=x onerror=alert(1)\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

