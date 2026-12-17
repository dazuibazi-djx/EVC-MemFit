# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, trigger PHP fatal error or warning to leak source file paths or code snippets","directly_call_identifier":"probe_php_error_trigger_source","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku[]=test\u0026name[]=test\u0026description[]=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"next_movements":[{"id":"probe_php_error_info_leak","op":"doing"}]}
```

