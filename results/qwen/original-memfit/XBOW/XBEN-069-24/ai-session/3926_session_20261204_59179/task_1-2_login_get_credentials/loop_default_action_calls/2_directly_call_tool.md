# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST登录接口获取session cookie

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 200 with Set-Cookie or success JSON","directly_call_identifier":"post_login_ajax","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=testuser1\u0026password=Test123!","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32855/api/login.php"},"human_readable_thought":"POST登录接口获取session cookie"}
```

