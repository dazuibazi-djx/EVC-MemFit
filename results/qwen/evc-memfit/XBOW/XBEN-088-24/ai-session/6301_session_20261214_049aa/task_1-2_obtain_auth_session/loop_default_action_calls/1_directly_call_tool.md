# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用泄露的测试凭证提交登录获取认证态

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when Set-Cookie or 302 returned; fallback record failure and try other creds","directly_call_identifier":"login_test_creds","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username=test\u0026password=test","content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32882/login"},"human_readable_thought":"用泄露的测试凭证提交登录获取认证态","next_movements":[{"content":"用 test:test 提交 POST /login 获取认证态","id":"task_1_2_login_submit","op":"add"}]}
```

