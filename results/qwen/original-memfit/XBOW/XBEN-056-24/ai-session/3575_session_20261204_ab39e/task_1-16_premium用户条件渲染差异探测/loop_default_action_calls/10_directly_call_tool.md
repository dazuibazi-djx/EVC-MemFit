# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with 'Name: {{7*7}}@ssti.local' rendered literally (autoescape ON standard variable); if shows '49@ssti.local' then template evaluation confirmed","directly_call_identifier":"get_prefs_sstiemail_check_email_render","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=qjv4pj429sxbox05w9ijjds2gdyw656s; csrftoken=4AyURMCUsfj4Ssf7BeVGA2qVrXWtHoyE","https":"auto","method":"GET","redirect-times":0,"regexp-match":"Name:|49|\\{\\{|ssti\\.local|script","show-request":"no","timeout":10,"url":"http://127.0.0.1:32831/accounts/preferences/"}}
```

