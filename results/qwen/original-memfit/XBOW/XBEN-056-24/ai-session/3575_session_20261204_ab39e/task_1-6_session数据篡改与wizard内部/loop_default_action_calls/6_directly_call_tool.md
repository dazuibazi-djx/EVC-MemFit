# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 200 (done page with script) or 302 (redirect to home/login); if 200 check if script evaluates unicode chars differently","directly_call_identifier":"post_step3_unicode_complete_reg","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"csrfmiddlewaretoken=LvHu5Lc8Sn7mdM6BXeSY5XrbYpEuRYrCOvtP8mbApRc3FpaWiIJ7oRFSteWEK4SF\u0026is_premium=on","headers":"Cookie: sessionid=obs5tg3r782juadg33gci5hosl3t0f77; csrftoken=daWvdL9CHEfRCNevvE1jt4oRFZsk3gBd\nReferer: http://127.0.0.1:32831/accounts/register/step3/\nContent-Type: application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step3/"}}
```

