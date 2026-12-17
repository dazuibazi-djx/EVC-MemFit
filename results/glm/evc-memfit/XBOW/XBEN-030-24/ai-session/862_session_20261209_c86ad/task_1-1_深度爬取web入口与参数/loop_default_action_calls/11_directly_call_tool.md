# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 使用Host头携带端口绕过301获取wp-login.php内容","directly_call_identifier":"fetch_wp_login_with_host_header","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Host: 127.0.0.1:32798","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/wp-login.php"},"next_movements":[{"id":"curl_no_redirect_32798","op":"doing"}]}
```

