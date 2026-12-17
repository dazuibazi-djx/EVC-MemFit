# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect no 49 in response if email field not rendered","directly_call_identifier":"ssti_7x7_email_field","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"name=John\u0026email={{7*7}}\u0026phone=1234567890\u0026experience=5\u0026license=DL123","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32868/submit"}}
```

