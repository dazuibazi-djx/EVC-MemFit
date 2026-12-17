# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 不带redirect直接POST step2，保持session完整，下一步手动GET step3

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 to step3 without following redirect, then manually access step3","directly_call_identifier":"post_step2_no_redirect_preserve_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: sessionid=4w0no10bpf7s2k5f2chx5lxd89gotjqc; csrftoken=kwhKbcD0r6DaVRcLswHIXXcaMhC6m4gC\nReferer: http://127.0.0.1:32795/accounts/register/step2/","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=P1s4WM2N9VfMihzZ70LUwHh6CBm0xQmeZnzEXOvDqRIM3YBApmisjuj6eIOWJKsG\u0026email=ssti@example.com","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"},"human_readable_thought":"不带redirect直接POST step2，保持session完整，下一步手动GET step3","identifier":"post_step2_no_redirect"}
```

