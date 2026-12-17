# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if 403 resolved and response or step2 contains UA_SSTI/XFF_SSTI rendered","directly_call_identifier":"post_step1_header_injection_fixed","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"csrfmiddlewaretoken=KMOclNh4lDPW399uPiPDYLrTL5912Zz5rkJ2f6DiWUGJwcI4rHd9sFPaVPJsRT41\u0026name=TestName\u0026password=TestPass1234","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step1/"}}
```

