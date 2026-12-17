# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 200 with login error page; will check if username field echoes back template-evaluated result (49) instead of literal {{ 7*7 }}","directly_call_identifier":"login_probe_ssti_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=W0sI7BpuJUpmkLzOgS9hS2JmobBtwCFi","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=4BHIdWEANTWXAWfhMXMhWGeGiQGpPOPQQrZganTUmDb9KxEVSFLoEyNSwR7IbgkY\u0026username={{ 7*7 }}\u0026password={{ 6*8 }}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/accounts/login/"}}
```

