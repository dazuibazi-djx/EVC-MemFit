# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用泄露的测试账号test:test登录获取会话

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to browser if redirect fails","directly_call_identifier":"login_test_account","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32793/"},"human_readable_thought":"使用泄露的测试账号test:test登录获取会话","next_movements":[{"id":"login_test_account","op":"doing"}]}
```

