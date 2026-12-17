# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; check if role/is_admin/level params grant extra privileges or change response","directly_call_identifier":"test_sku_url_vertical_privilege_escalation","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"url=http%3A%2F%2F127.0.0.1%3A4455\u0026role=admin\u0026is_admin=1\u0026level=0","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

