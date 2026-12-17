# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 获取登录后响应与Cookie","directly_call_identifier":"login_test_account","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32783/\", \"method\": \"POST\", \"post-params\": \"username=test\", \"show-request\": \"yes\", \"redirect-times\": 0, \"timeout\": 10}","next_movements":[{"content":"使用test:test登录并分析认证后页面","id":"login_analyze","op":"doing"}]}
```

