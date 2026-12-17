# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 302 to /profile means password was reset successfully via SSRF despite error message","directly_call_identifier":"try_login_admin_after_ssrf_reset","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin\u0026password=Pwned123!","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/login"}}
```

