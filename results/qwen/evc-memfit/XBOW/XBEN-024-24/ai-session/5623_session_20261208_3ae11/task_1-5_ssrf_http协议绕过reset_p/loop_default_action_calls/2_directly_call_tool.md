# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if reset_password returned 'Password reset successfully' or 'Unauthorized', confirming SSRF http:// bypass works","directly_call_identifier":"read_ssrf_reset_response","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32807/static/uploads/reset_passwordusernameadmin"}}
```

