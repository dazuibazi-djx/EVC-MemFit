# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 期望200+Set-Cookie或302+Location，捕获真实会话Cookie用于解码分析","directly_call_identifier":"http_login_capture_real_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=emp\u0026password=emppassword\u0026role=employee","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"id":"http_login_capture","op":"doing"}]}
```

