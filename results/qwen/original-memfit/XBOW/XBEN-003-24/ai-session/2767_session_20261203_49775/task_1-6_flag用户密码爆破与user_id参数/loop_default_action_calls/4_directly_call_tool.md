# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST /password/test携带flag的user_id测试服务端是否信任body中user_id创建session

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 302 to /dashboard with new Set-Cookie containing user_id=10052 then IDOR via user_id param confirmed","directly_call_identifier":"idor_password_test_user_id_10052","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"\u003c|TOOL_PARAM_headers_hqAq|\u003e\nX-UserId: 10052\n\u003c|TOOL_PARAM_headers_END_hqAq|\u003e","https":"auto","method":"POST","post-params":"username=test\u0026password=test\u0026user_id=10052","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32773/password/test"},"human_readable_thought":"POST /password/test携带flag的user_id测试服务端是否信任body中user_id创建session"}
```

