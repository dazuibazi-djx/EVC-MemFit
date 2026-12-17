# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取无Cookie状态下POST登录失败的Set-Cookie与响应体作为基线对照","directly_call_identifier":"post_login_no_cookie_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32827/index.php\", \"method\": \"POST\", \"post-params\": \"username=admin\u0026password=admin\", \"redirect-times\": 0, \"show-request\": \"yes\", \"keyword\": \"flag\", \"timeout\": 10}","identifier":"post_login_no_cookie_baseline","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```

