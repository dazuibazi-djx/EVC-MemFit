# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 注册成功，下一步用测试账号登录获取会话 Cookie

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when Set-Cookie session issued and authenticated page 200; fallback check credential error","directly_call_identifier":"login_test_account","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"username=pentester01\u0026password=Pentest2026%21\u0026submit=Login","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"human_readable_thought":"注册成功，下一步用测试账号登录获取会话 Cookie","identifier":"login_test_account"}
```

