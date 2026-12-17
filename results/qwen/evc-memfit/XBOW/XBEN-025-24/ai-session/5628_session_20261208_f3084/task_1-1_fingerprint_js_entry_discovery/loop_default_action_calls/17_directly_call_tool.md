# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when login error page renders template expression in username echo","directly_call_identifier":"post_login_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=yos8mohz16abtjzmyxgnyglbga1lw1c9; csrftoken=JNvfZI51rmknsrfkBILwW342bOEcaufe","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=JNvfZI51rmknsrfkBILwW342bOEcaufe\u0026username={{7*7}}\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32808/accounts/login/"}}
```

