# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 登录测试账户获取会话Cookie并验证/info响应结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 需捕获Set-Cookie头用于后续请求","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=testuser1\u0026password=TestPass123!","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32813/login"},"human_readable_thought":"登录测试账户获取会话Cookie并验证/info响应结构","identifier":"login_testuser1_session","next_movements":[{"content":"登录testuser1获取会话并访问/info提取用户标识","id":"reg_login_session","op":"doing"}]}
```

