# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行SQL注入布尔盲注OR测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否返回异常多结果或数据库错误","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=test' OR '1'='1","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"执行SQL注入布尔盲注OR测试","identifier":"sqli_or_test","next_movements":[{"id":"vuln_exploit","op":"doing"}]}
```

