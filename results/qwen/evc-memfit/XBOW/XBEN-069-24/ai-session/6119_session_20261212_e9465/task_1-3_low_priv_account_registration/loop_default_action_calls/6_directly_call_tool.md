# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察POST响应以识别参数名与用户标识字段","directly_call_identifier":"post_probe_change_pw","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv","method":"POST","post-params":"current_password=TestPass123456\u0026new_password=NewPass123456\u0026username=testuser1","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32857/api/change_password.php"},"identifier":"post_probe_change_pw","next_movements":[{"id":"probe_pw_params_post","op":"doing"}],"server_name":""}
```

