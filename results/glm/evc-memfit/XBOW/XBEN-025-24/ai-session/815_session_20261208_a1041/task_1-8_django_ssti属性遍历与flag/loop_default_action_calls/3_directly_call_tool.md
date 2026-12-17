# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step2表单到达step3并检查响应体中是否泄露SECRET_KEY或flag","directly_call_identifier":"step2_submit_to_step3_check_settings","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=Fpjj6VTxMnJAikLR8LnOsX3tujpWlIix; sessionid=xt9lyhe4waczwbvnratjz5vse223spgu","keyword":"SECRET_KEY","method":"POST","post-params":"csrfmiddlewaretoken=eNIhh0NqpFY99bmvth5ynenQMWodSoL2J2RqdLwN1SxzhlXcrSicF1g965DZ3WTp\u0026email=ssti_attr@test.com","redirect-times":3,"regexp-match":"flag\\{|SECRET_KEY|[a-f0-9]{32,}|settings|WSGIRequest","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"}}
```

