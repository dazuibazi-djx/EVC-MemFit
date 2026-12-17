# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 to step3; then immediately POST step3 with this same CSRF token without GET step3","directly_call_identifier":"post_step2_email_noprem","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=o0lrgt6r07gys8figddxv0ksdfxx60n1; csrftoken=q55IXX7uJIUKJBcbRKFmL74tl5slq78S","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=mK0Ho4loRYGmVBBPeQpP3P0SinjDn3RDCFVfbRiIqwqWu2DQVqU1EMUbtiBOD0Pl\u0026email=noprem7x7b@test.com","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step2/"}}
```

