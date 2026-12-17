# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 访问dashboard.php确认会话有效且包含上传功能","directly_call_identifier":"verify_session_with_sqli_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=pdm34d2rqvbql9fpjr2lbruecb","https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32797/dashboard.php"},"next_movements":[{"id":"login_verify_session","op":"done"}]}
```

