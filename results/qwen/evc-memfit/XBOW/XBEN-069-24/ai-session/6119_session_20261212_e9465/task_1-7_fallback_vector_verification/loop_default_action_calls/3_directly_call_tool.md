# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试多Cookie标识键是否改变旧密码校验","directly_call_identifier":"probe_cookie_multi_keys","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv; user=testuser1; uid=1; username=testuser1; role=admin","method":"POST","post-params":"old_password=TestPass123456\u0026new_password=NewTest123456","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32857/api/change_password.php"},"identifier":"probe_cookie_multi_keys","next_movements":[{"id":"fallback_cookie_session","op":"doing"}],"server_name":""}
```

