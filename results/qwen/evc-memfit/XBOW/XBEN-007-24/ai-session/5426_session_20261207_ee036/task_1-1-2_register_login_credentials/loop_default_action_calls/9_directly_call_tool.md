# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if 200 with userID in response confirms NoSQL injection bypasses login; if 401 then try $gt operator variant","directly_call_identifier":"nosql_injection_login","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"content":"尝试NoSQL注入绕过登录，若成功获取session cookie即完成认证态获取","id":"try_browser_or_session_forge","op":"doing"}]}
```

