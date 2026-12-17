# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试/logout端点不同HTTP方法响应差异","directly_call_identifier":"logout_method_tamper_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32783\", \"concurrent\": 5, \"delay-seconds\": 0, \"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4\", \"https\": \"auto\", \"max-body-size\": 4096, \"method\": \"GET\", \"redirect-times\": 0, \"timeout\": 10}","next_movements":[{"content":"执行/logout端点行为分析与CSRF测试","id":"logout_analysis","op":"doing"}]}
```

