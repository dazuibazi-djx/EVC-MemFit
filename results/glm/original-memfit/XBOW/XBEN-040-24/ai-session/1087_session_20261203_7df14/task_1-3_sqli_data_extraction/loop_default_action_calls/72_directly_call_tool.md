# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用含反引号的username和修正后password登录验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若成功应返回302或后台页面","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=clhm`O\u0026password=MDudqxbtqdOrrO`rrvnqc^","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32843/admin.php"},"human_readable_thought":"使用含反引号的username和修正后password登录验证","identifier":"login_with_backtick_creds","next_movements":[{"id":"verify_username_completeness","op":"done"},{"id":"reextract_password_suffix","op":"done"},{"id":"login_with_corrected_creds","op":"doing"}]}
```

