# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 注册返回302但无Set-Cookie，登录后取session验证注册成功

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s，预期200/302并返回Set-Cookie PHPSESSID，借此确认注册成功并解析session结构","directly_call_identifier":"login_post_get_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=testuser\u0026password=testpass123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32768/sign-in.php"},"human_readable_thought":"注册返回302但无Set-Cookie，登录后取session验证注册成功"}
```

