# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对比POST登录失败响应与GET基线响应差异，分析校验逻辑

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取POST登录失败完整响应以对比基线","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32827/index.php\", \"method\": \"POST\", \"post-params\": \"username=admin\u0026password=wrongpass\", \"headers\": \"Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjU6ImFkbWluIjtzOjg6InBhc3N3b3JkIjtzOjU6ImFkbWluIjt9\", \"redirect-times\": 0, \"show-request\": \"yes\", \"keyword\": \"flag\", \"timeout\": 10}","human_readable_thought":"对比POST登录失败响应与GET基线响应差异，分析校验逻辑","identifier":"analyze_login_response_diff","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```

