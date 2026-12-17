# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 302 returned; check if sku_system.php later shows unencoded HTML tags","directly_call_identifier":"test_stored_xss_sku_add_html_tags","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=\u003cb\u003ebold\u003c/b\u003e\u0026name=\u003ci\u003eitalic\u003c/i\u003e\u0026description=\u003ca href=javascript:alert(1)\u003elink\u003c/a\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

