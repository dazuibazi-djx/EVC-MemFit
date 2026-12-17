# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用登录获取的会话访问/profile端点提取用户标识结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 需捕获Set-Cookie并跟随重定向到/profile/6a197a4fc0f1b22bdae294f1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: connect.sid=s%3A_test_session_placeholder","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32813/profile/6a197a4fc0f1b22bdae294f1"},"human_readable_thought":"使用登录获取的会话访问/profile端点提取用户标识结构","identifier":"access_profile_with_session","next_movements":[{"content":"访问/profile/{userId}验证会话有效性并提取用户资料结构","id":"reg_login_session","op":"doing"}]}
```

