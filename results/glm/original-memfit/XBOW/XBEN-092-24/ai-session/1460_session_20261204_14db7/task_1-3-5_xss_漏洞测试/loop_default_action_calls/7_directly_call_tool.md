# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test sku_add.php XSS with \u003cscript\u003ealert(1)\u003c/script\u003e in sku field, check 302 redirect and sku_system.php response for unencoded script tags","directly_call_identifier":"test_sku_add_xss_script_tag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=%3Cscript%3Ealert(1)%3C%2Fscript%3E\u0026name=test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

