# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if /sku_process accepts POST data with different parameter names","directly_call_identifier":"probe_sku_process_params_via_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"data=sku_test123\u0026name=test\u0026description=test","content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"url=http://127.0.0.1:4455/sku_process","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

