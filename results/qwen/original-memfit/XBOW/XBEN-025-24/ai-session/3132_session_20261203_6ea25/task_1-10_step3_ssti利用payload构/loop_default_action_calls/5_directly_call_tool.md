# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, POST step2 with email to complete registration flow, then check step3 for {{ request.path }} rendering in dynamic JS alert","directly_call_identifier":"post_step2_email_ssti_request_path","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: sessionid=h1o9um8cwm7egmgfo53qg0xw1cmnrc6u; csrftoken=JavP1iWf5kUCE7mVHGeBCRxmPuWohXZp\nReferer: http://127.0.0.1:32795/accounts/register/step2/","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=aVdc8eDw4jGj6alXXRjM48MvTBBIh2cFJVyRZmpBZtqLA7xIunndwP9HyVnWoP1U\u0026email=ssti@example.com","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"}}
```

