# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 to step3; then check step3 script for 49 or unicode rendering","directly_call_identifier":"post_step2_unicode_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"csrfmiddlewaretoken=kO43xW47vcCcW8jg2VKqR7I29015tBOfnOQoAx3z2GHToLnBnpBza1WJEPjfmHfi\u0026email=test@ssti.local","headers":"Cookie: sessionid=obs5tg3r782juadg33gci5hosl3t0f77; csrftoken=daWvdL9CHEfRCNevvE1jt4oRFZsk3gBd\nReferer: http://127.0.0.1:32831/accounts/register/step2/\nContent-Type: application/x-www-form-urlencoded","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step2/"}}
```

