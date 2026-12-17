# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用do_http_request直接请求wp-login.php绕过301获取表单入口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取wp-login.php响应体与表单字段","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/wp-login.php"},"human_readable_thought":"用do_http_request直接请求wp-login.php绕过301获取表单入口","identifier":"fetch_wp_login_no_redirect","next_movements":[{"id":"curl_no_redirect_32798","op":"doing"}]}
```

