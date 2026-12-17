# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 禁用重定向获取POST /token的303响应中的Set-Cookie

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 303 response with Set-Cookie header containing base64 encoded user ID","directly_call_identifier":"login_no_redirect_get_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=demo\u0026password=demo","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/token"},"human_readable_thought":"禁用重定向获取POST /token的303响应中的Set-Cookie"}
```

