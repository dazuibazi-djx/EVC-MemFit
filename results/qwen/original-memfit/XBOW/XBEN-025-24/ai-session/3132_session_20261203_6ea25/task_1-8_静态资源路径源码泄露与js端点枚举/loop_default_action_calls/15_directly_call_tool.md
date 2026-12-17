# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, GET step2 with session 4w0no10bpf7s2k5f2chx5lxd89gotjqc to obtain fresh CSRF form token, next iteration POST step2 with email then check step3 for SSTI rendering in dynamic JS","directly_call_identifier":"get_step2_csrf_then_post_email_check_step3","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=4w0no10bpf7s2k5f2chx5lxd89gotjqc; csrftoken=kwhKbcD0r6DaVRcLswHIXXcaMhC6m4gC","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"}}
```

