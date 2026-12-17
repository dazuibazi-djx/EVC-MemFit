# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 1-5-1 需要 JWT，先注册测试账号

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 注册成功响应留档，随后登录获取会话","directly_call_identifier":"register_test_account","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=testuser01\u0026password=testpass01","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32885/register"},"human_readable_thought":"1-5-1 需要 JWT，先注册测试账号","next_movements":[{"content":"注册测试账号并登录获取会话，为 JWT 篡改测试准备 token","id":"jwt_get_session","op":"add"}],"server_name":""}
```

