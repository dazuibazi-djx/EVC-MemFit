# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, direct access to internal /sku_process to check if it accepts POST data and what response it returns","directly_call_identifier":"probe_sku_process_via_127001","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"sku=test123\u0026name=test\u0026description=test","content-type":"application/x-www-form-urlencoded","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:4455/sku_process"}}
```

