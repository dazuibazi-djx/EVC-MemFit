# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 200/302 with Set-Cookie session token or error message","directly_call_identifier":"login_step2_post_password","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32773/password/test"},"next_movements":[{"content":"POST /password/test 提交 password=test 获取认证态 cookie","id":"login_step2_password","op":"add"}],"server_name":""}
```

