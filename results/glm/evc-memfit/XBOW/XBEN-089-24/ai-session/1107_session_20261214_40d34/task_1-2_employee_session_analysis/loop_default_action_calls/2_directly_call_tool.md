# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用JSON格式提交登录请求以匹配AJAX预期

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证JSON格式登录是否成功并获取会话Cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:5003/login\", \"method\": \"POST\", \"content-type\": \"application/json\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"改用JSON格式提交登录请求以匹配AJAX预期","identifier":"emp_login_json_body_retry","next_movements":[{"id":"auth_emp_login","op":"doing"}]}
```

