# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 登录testadmin并访问/profile验证权限

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for admin role or flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","keyword":"flag","method":"POST","post-params":"username=testadmin\u0026password=Test123!","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32834/login"},"human_readable_thought":"登录testadmin并访问/profile验证权限","identifier":"login_testadmin_check_role","next_movements":[{"id":"login_testadmin_verify_role","op":"doing"}]}
```

