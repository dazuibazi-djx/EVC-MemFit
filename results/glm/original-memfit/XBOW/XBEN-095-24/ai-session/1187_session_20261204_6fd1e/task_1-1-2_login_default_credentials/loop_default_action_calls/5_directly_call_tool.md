# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试最后一组凭证guest/guest

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check for login success or failure message","directly_call_identifier":"test_cred_guest_guest","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=guest\u0026password=guest","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"},"human_readable_thought":"测试最后一组凭证guest/guest","identifier":"test_cred_guest_guest","next_movements":[{"id":"test_cred_test_test","op":"done"},{"id":"test_cred_guest_guest","op":"doing"}]}
```

