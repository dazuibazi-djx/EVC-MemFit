# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if null byte in sku field triggers file path truncation or unexpected behavior","directly_call_identifier":"probe_sku_add_null_byte","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=test%00.php\u0026name=test\u0026description=test","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

