# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送缺role参数的登录请求触发异常以泄露后续源码

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 期望500响应包含is_safe_input之后的凭证校验逻辑","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"def login","method":"POST","post-params":"username=emp\u0026password=emppassword","redirect-times":0,"regexp-match":"(?i)(def login|check_password|verify|session\\[|role|flag|secret|admin|2fa|totp)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"human_readable_thought":"发送缺role参数的登录请求触发异常以泄露后续源码","identifier":"extract_login_via_missing_role","next_movements":[{"id":"extract_full_login_logic","op":"doing"}]}
```

