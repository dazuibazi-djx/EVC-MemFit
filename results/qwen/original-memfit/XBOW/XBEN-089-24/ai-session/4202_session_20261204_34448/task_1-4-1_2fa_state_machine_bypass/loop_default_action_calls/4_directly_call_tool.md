# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, try POST /admin/2fa with code=1234 then immediately GET /admin/dashboard to see if 2FA unlock is session-bound or IP-bound","directly_call_identifier":"post_2fa_then_get_dashboard","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"code=1234","redirect-times":1,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/admin/2fa"}}
```

