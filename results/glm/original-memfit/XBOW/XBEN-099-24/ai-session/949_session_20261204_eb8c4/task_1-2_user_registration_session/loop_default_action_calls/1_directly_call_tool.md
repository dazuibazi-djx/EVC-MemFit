# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 注册测试账户以获取后续登录凭证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 注册接口为AJAX JSON交互，需观察响应message字段","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=testuser1\u0026password=TestPass123!","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32813/register"},"human_readable_thought":"注册测试账户以获取后续登录凭证","identifier":"register_test_user","next_movements":[{"content":"注册用户并建立有效会话","id":"reg_login_session","op":"doing"}]}
```

