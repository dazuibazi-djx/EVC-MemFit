# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行无Cookie直接GET /home.php测试未授权访问

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32812/home.php\", \"method\": \"GET\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"执行无Cookie直接GET /home.php测试未授权访问","identifier":"home_unauth_no_cookie_test","next_movements":[{"content":"首页未授权资源访问测试","id":"home_unauth_access_test","op":"doing"}]}
```

