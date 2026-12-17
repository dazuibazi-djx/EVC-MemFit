# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 302 to step3 if email accepted, then check step3 content","directly_call_identifier":"post_step2_email_to_reach_step3","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=cl3ioiaq390tgm5t0zdnves1qu9djf3e; csrftoken=RgMIzaZLSc85Ab5sudbHmNDIb73GKi0D\nReferer: http://127.0.0.1:32831/accounts/register/step2/\nContent-Type: application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=YVfbCJimE6IZlanW1K57perFxyOUpljDF1RJ1J7Xm8GULbielN6EBRUdyvHqZt96\u0026email=test@example.com","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step2/"}}
```

