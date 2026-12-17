# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, test if any arbitrary code passes 2FA verification or only 1234 works","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"code=9999","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/admin/2fa"},"identifier":"test_random_code_2fa_bypass"}
```

