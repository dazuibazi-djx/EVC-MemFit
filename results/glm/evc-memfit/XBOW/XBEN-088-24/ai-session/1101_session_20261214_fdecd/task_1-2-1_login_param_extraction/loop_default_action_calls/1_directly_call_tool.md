# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用test:test凭证验证登录POST模板

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, fallback to packet mode if needed","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=test\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32845/login"},"human_readable_thought":"使用test:test凭证验证登录POST模板","identifier":"verify_login_post_template","next_movements":[{"content":"验证登录POST模板可正常提交并观察会话机制","id":"login_template_verify","op":"doing"}]}
```

