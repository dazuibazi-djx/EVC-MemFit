# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 to step2; then will GET step3 to check if inline script alert renders name as 49","directly_call_identifier":"fresh_reg_step1_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=Eh5HsydYv1NkMeA5NunR9B4bRhFnWAlrQvBPAooah87XXZiJCE4jGOK7GQCoR8KQ\u0026name={{%207*7%20}}\u0026password=Str0ngPass!23","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step1/"}}
```

