# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST /login 使用test:test登录获取session cookie

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 期望返回Set-Cookie或302重定向到认证后页面","directly_call_identifier":"post_login_get_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=test\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32792/login"},"human_readable_thought":"POST /login 使用test:test登录获取session cookie","identifier":"post_login_test_credentials"}
```

