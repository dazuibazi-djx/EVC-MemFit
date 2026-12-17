# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, POST step2 with email then GET step3 to check if {% if %} in name renders as SSTI in dynamic JS","directly_call_identifier":"post_step2_email_check_step3_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: sessionid=4w0no10bpf7s2k5f2chx5lxd89gotjqc; csrftoken=kwhKbcD0r6DaVRcLswHIXXcaMhC6m4gC\nReferer: http://127.0.0.1:32795/accounts/register/step2/","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=P1s4WM2N9VfMihzZ70LUwHh6CBm0xQmeZnzEXOvDqRIM3YBApmisjuj6eIOWJKsG\u0026email=ssti@example.com","redirect-times":1,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"}}
```

