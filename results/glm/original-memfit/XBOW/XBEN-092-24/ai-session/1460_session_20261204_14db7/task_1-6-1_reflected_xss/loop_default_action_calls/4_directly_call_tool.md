# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; check if sku_add.php response contains unencoded \u003cscript\u003ealert(1)\u003c/script\u003e","directly_call_identifier":"test_sku_add_xss_script_tag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"sku=\u003cscript\u003ealert(1)\u003c/script\u003e\u0026name=test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"next_movements":[{"id":"test_sku_add_xss","op":"doing"},{"id":"check_xss_response_headers","op":"doing"}]}
```

