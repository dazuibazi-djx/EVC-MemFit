# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check login response for admin/password","directly_call_identifier":"test_admin_password_credentials","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"secret","method":"POST","post-params":"username=admin\u0026password=password","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32861/sign-in.php"},"next_movements":[{"id":"test_default_credentials","op":"doing"}]}
```

