# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if SQLi in POST login username works, response shows a user's welcome or different redirect vs User not found","directly_call_identifier":"sqli_post_login_username","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=' OR '1'='1","redirect-times":"0","show-request":"yes","timeout":"10","url":"http://127.0.0.1:32771/"}}
```

