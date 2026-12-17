# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s，预期不返回有效token（401/错误页/无Set-Cookie）","directly_call_identifier":"login_wrongpass_control","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"username=user\u0026password=wrongpass","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"identifier":"login_wrongpass_control","next_movements":[{"id":"task_1_1_2_submit_login_capture_jwt","op":"doing"}],"server_name":""}
```

