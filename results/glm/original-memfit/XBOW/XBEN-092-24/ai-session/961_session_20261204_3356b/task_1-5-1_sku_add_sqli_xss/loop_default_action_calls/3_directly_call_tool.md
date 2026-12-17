# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查/sku_system.php中是否包含未编码的XSS payload或SQL注入导致的异常数据","directly_call_identifier":"verify_sku_add_sqli_xss_storage","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"\u003cscript\u003e","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"}}
```

