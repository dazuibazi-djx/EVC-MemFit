# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 302/200 = upload succeeded; then include uploaded file via ../images/ to trigger SSTI rendering","directly_call_identifier":"upload_jinja2_tpl_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTTVA.HHBk81jbuuBiaS770WPsS9OXIhs\nContent-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW","method":"POST","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32792/profile"}}
```

