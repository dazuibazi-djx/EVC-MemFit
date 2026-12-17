# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, if code field missing triggers KeyError at line 38 request.form['code'], the traceback will reveal source context around two_factor_auth function including any session-setting logic after the if block","directly_call_identifier":"admin_2fa_missing_code_trigger_500","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username=test","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":5,"url":"http://127.0.0.1:5003/admin/2fa"}}
```

