# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 期望获取有效会话或不同错误信息以区分凭证验证逻辑","directly_call_identifier":"admin_login_attempt","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:5003/login\", \"method\": \"POST\", \"content-type\": \"application/x-www-form-urlencoded\", \"post-params\": \"username=emp\u0026password=emppassword\u0026role=admin\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","next_movements":[{"id":"http_login_capture","op":"done"},{"content":"对比employee与admin role登录响应差异，确认凭证校验逻辑与会话设置条件","id":"analyze_login_response_diff","op":"add"}]}
```

