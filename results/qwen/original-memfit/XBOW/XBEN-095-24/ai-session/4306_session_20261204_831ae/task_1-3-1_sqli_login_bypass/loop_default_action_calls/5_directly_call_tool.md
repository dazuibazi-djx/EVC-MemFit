# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","body_placeholder":true,"directly_call_expectations":"~3s, if response differs from 'Error!' (536B) then bypass worked; try payload that doesn't need comment char","directly_call_identifier":"sqli_login_or_no_comment","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Content-Type: application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"}}
```

