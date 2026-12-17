# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; 获取正常错误凭据的False基线响应","directly_call_identifier":"sqli_baseline_false","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin\u0026password=wrongpass\u0026submit=submit","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/index.php"},"next_movements":[{"content":"发送正常错误凭据建立False基线","id":"sqli_false_baseline","op":"doing"},{"content":"发送恒真注入payload建立True候选基线","id":"sqli_true_baseline","op":"add"},{"content":"对比True/False响应差异记录判定特征","id":"sqli_compare_diff","op":"add"}],"server_name":""}
```

