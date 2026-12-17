# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 提交step2表单到step3但禁用重定向以捕获step3原始响应体中的MRO回显","directly_call_identifier":"step2_submit_mro_no_redirect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=GuktZTDv2eRllZ8tHhYCz5LU5li1VVvO; sessionid=ddpf2c3rzkw7p45dyk7jiq34h1ycqenz","keyword":"__mro__","method":"POST","post-params":"csrfmiddlewaretoken=6i0Yp5DlbAsgS2RmhJvpxO3gp1bdUOmbCCaheO6G3E9r3RPFOQjRWJE0kcj4FzHP\u0026email=mro_final@test.com","redirect-times":0,"regexp-match":"__mro__|WSGIRequest|HttpRequest|object|flag\\{|builtins|subclasses|alert","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"identifier":"step2_submit_mro_no_redirect","next_movements":[{"id":"ssti_mro_chain_probe","op":"doing"}]}
```

