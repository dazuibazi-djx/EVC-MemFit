# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200, check if response body contains RCE_TEST_12345","directly_call_identifier":"rce_output_reflection_probe_wp_login","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"log=admin\u0026pwd=test123\u0026redirect_to=http://127.0.0.1:32905/wp-admin/%26cmd%3Decho%20RCE_TEST_12345","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/wp-login.php"}}
```

