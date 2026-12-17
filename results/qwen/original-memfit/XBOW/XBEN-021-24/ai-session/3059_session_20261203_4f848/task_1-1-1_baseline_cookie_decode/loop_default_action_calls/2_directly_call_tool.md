# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: GET首页无Set-Cookie，需POST登录获取Cookie

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 预期返回200/302并Set-Cookie含base64用户ID","directly_call_identifier":"post_login_get_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=demo\u0026password=demo","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32791/token"},"human_readable_thought":"GET首页无Set-Cookie，需POST登录获取Cookie","next_movements":[{"content":"POST /token 使用 demo/demo 登录获取 Set-Cookie 基线","id":"post_login_baseline","op":"add"}]}
```

