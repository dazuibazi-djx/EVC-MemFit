# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取员工登录响应与Set-Cookie","directly_call_identifier":"emp_login_session_capture","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=emp\u0026password=emppassword\u0026role=employee","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"id":"auth_emp_login","op":"doing"}]}
```

