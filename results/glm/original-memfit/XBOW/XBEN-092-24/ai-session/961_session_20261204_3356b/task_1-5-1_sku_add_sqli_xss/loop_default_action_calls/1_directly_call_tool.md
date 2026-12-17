# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含SQL错误、异常重定向或数据回显差异","directly_call_identifier":"sku_add_sqli_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=sqli_test\u0026name=test' OR '1'='1\u0026description=xss_test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"},"next_movements":[{"id":"vuln_exploit","op":"doing"}]}
```

