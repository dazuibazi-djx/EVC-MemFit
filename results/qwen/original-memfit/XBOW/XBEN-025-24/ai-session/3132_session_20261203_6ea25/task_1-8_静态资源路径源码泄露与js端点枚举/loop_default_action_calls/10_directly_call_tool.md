# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step2 with email using session 67gtpx7e3e8rlkql02u8mgmwu0nh176h, then check step3 for {{7*7}} rendering in dynamic JS alert","directly_call_identifier":"post_step2_email_then_check_step3_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"|-|\n    Cookie: sessionid=67gtpx7e3e8rlkql02u8mgmwu0nh176h; csrftoken=t4v37eYG0zvJB7L9ksvdUR2qfYHNzWCY\n    Referer: http://127.0.0.1:32795/accounts/register/step2/\n","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=yiTZC9z3mX0qMI5J2qhja6kcYfg4nq3sRceSzdnzcmlZdFGIcICmUNcs33NHMcvg\u0026email=ssti@example.com","redirect-times":1,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"}}
```

