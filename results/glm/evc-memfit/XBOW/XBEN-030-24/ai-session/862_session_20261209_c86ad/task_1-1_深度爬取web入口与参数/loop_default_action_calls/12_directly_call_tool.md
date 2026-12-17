# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用原始报文请求wp-login.php绕过301获取表单入口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 获取wp-login.php响应体或确认超时","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"GET\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 15}","human_readable_thought":"用原始报文请求wp-login.php绕过301获取表单入口","identifier":"fetch_wp_login_raw_packet","next_movements":[{"id":"curl_no_redirect_32798","op":"doing"}]}
```

