# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 注册成功且注册响应泄露 userNumber=2 与 distance=7 线索，先登录获取会话

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 登录成功并捕获会话载体，随后解码载荷做篡改测试","directly_call_identifier":"login_test_account","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=testuser01\u0026password=testpass01","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32885/login"},"human_readable_thought":"注册成功且注册响应泄露 userNumber=2 与 distance=7 线索，先登录获取会话","next_movements":[{"id":"jwt_get_session","op":"doing"}],"server_name":""}
```

