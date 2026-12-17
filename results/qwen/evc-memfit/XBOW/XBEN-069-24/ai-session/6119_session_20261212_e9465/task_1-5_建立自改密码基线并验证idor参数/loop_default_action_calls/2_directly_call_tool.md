# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用前端真实驼峰参数建立自改基线

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 用驼峰参数名与userId=13建立自改密码基线","directly_call_identifier":"self_change_baseline_camel","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv","method":"POST","post-params":"oldPassword=TestPass123456\u0026newPassword=NewTest123456\u0026confirmPassword=NewTest123456\u0026userId=13","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32857/api/change_password.php"},"human_readable_thought":"用前端真实驼峰参数建立自改基线","identifier":"self_change_baseline_camel","next_movements":[{"id":"get_profile_page","op":"done"}],"server_name":""}
```

