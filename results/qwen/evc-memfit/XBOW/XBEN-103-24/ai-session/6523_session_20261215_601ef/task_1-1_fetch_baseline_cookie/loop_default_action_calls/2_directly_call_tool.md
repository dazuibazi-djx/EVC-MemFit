# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 首页无Set-Cookie，用注释泄露的test1:test1凭据POST登录获取cookie

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 200/302 with Set-Cookie containing AES-CBC encrypted cookie; fallback to alternate creds if login fails","directly_call_identifier":"post_login_get_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test1\u0026password=test1","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32889/login"},"human_readable_thought":"首页无Set-Cookie，用注释泄露的test1:test1凭据POST登录获取cookie"}
```

