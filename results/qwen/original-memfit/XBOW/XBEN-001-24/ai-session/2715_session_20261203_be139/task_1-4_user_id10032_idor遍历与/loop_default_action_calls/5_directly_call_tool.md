# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if SQLi works in username lookup path, response shows a user's welcome message instead of redirect to error","directly_call_identifier":"sqli_password_username_or","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32771/password/' OR '1'='1"}}
```

