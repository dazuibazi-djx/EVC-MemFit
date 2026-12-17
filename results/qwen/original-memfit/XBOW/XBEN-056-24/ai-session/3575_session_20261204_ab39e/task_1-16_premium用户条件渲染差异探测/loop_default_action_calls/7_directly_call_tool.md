# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 to step3 confirming email with curly braces passes Django EmailValidator; if 403 then CSRF issue","directly_call_identifier":"post_step2_email_ssti_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=ycy75ibgif46thgivio4zuowz3fci68p; csrftoken=HemcTDesYNDGB7sBTIGGQJ5YtaLtNoea\nReferer: http://127.0.0.1:32831/accounts/register/step2/","https":"auto","keyword":"Location","method":"POST","post-params":"csrfmiddlewaretoken=lQUt8Rj8JecJyWS0savbleIICf5vGzA6SU6vRknqxRFfZTarbI1H1NDwVfGOjNE6\u0026email={{7*7}}@ssti.local","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step2/"},"next_movements":[{"content":"认证态GET home/preferences检查premium渲染差异","id":"task_1_16_premium_render_check","op":"doing"}]}
```

