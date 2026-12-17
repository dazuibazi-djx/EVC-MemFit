# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe body for result set differences vs baseline","directly_call_identifier":"sqli_add_logic_and","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=1' AND '1'='2\u0026name=test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

