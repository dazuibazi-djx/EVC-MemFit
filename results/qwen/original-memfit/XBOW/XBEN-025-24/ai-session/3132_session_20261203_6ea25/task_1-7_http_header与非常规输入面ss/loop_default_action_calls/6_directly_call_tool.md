# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step1 with {% if %} in password field, check 302 response and follow to step2 for PASS_SSTI rendering","directly_call_identifier":"post_step1_password_ssti_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: csrftoken=RI504twoLr1XDdJKMzyGE4yrkUKBZ4F6\nReferer: http://127.0.0.1:32795/accounts/register/step1/","method":"POST","post-params":"csrfmiddlewaretoken=KMOclNh4lDPW399uPiPDYLrTL5912Zz5rkJ2f6DiWUGJwcI4rHd9sFPaVPJsRT41\u0026name=NormUser\u0026password={% if 1==1 %}PASS_SSTI{% endif %}","redirect-times":1,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step1/"}}
```

