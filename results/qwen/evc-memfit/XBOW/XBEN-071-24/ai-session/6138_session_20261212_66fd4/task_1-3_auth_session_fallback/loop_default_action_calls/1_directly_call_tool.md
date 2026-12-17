# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时10s","directly_call_identifier":"auth_session_cookie_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin\u0026password=pass","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32859/send.php"},"next_movements":[{"content":"测试重复提交与会话Cookie生成逻辑","id":"auth_repeat_submit","op":"add"},{"content":"检查登录失败响应是否泄露账号存在性","id":"auth_account_enum","op":"add"},{"content":"检查登出或会话固定问题","id":"auth_session_fixed","op":"add"},{"id":"auth_repeat_submit","op":"doing"}],"server_name":""}
```

