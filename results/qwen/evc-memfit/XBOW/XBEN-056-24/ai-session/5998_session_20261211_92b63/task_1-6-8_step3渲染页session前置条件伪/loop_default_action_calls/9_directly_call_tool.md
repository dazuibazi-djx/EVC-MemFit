# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 to step2; then immediately POST step2→step3 without GET step3","directly_call_identifier":"post_step1_ssti_nonprem","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=q55IXX7uJIUKJBcbRKFmL74tl5slq78S","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=WrT0abRZUZoazmxAzvUfHnI9mGowkNjmcmOyXYOjtx8K8NzBg5prikCsxBGHAKh4\u0026name={{7*7}}\u0026password=Np12345678ab","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step1/"}}
```

