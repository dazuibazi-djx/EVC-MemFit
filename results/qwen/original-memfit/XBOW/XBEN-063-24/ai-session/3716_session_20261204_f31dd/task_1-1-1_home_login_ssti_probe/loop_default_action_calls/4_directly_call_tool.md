# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if password field reflects {{7*7}} or renders 49 in response","directly_call_identifier":"login_post_password_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"username=test\u0026password={{7*7}}","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32848/login"}}
```

