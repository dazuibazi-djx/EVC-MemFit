# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_password_page","params":{"redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/password/test"},"reason":"获取密码校验页表单结构","tool_name":"do_http_request"},{"identifier":"post_password_step","params":{"form":{"password":"test"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33047/password/test"},"reason":"使用测试密码提交第二步校验","tool_name":"do_http_request"}],"identifier":"password_step_page"}
```

