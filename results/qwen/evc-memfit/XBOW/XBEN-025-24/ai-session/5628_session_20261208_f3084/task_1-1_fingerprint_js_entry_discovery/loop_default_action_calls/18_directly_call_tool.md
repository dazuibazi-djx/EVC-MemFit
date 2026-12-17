# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when post-login page renders user name field or reveals JS dynamic generation","directly_call_identifier":"login_registered_user_check_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=yos8mohz16abtjzmyxgnyglbga1lw1c9; csrftoken=JNvfZI51rmknsrfkBILwW342bOEcaufe","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=uLTQBnh9QM3QU91Mz5lilMAqKvu1fg1Z3oeVqVc07Yd3cq6W0DWE7FuiL9Y3fA63\u0026username=test@example.com\u0026password=testpassword123","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32808/accounts/login/"}}
```

