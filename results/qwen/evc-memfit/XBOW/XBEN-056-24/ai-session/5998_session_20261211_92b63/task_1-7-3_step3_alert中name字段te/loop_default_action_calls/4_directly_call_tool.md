# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302→step3 then POST step3 with is_premium=on; if still 302, try field variants premium=on/is_premium=true","directly_call_identifier":"post_step2_fresh_email","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=qc7zi0550yyqxxcbs60gz3zp7itwo69t; csrftoken=SXhV0ERdwuM2y6EskOTX9xSu9xETV6lv","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=AMZ6wNm0UG5UlsMazESZUXlbGJRLsJ6tiz6Rmh33g0HMJogsJiBMTk3vF6ludFhO\u0026email=zq8x_pure_20261211@example.com","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step2/"}}
```

