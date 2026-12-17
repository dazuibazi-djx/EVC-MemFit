# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step2表单并跟随重定向到step3，读取{{request.session}}在JS中的回显结果","directly_call_identifier":"submit_step2_read_step3_session_echo","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=egZe3DQGZwTRvZT0FhXsRk1OQfFlXUDo; sessionid=9a9tdy6v1pjemm5rjcfpygbny74mwg9a","keyword":"alert","method":"POST","post-params":"csrfmiddlewaretoken=QQanH3y0MaEq7PiOcAKicOEGtVfPQNTeUWZrAwewBwn7sE1EHHxATYvk90K0Dxms\u0026email=session_test@test.com","redirect-times":1,"regexp-match":"SessionStore|session|flag\\{|SECRET|key|WSGIRequest|QueryDict|alert","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"next_movements":[{"id":"ssti_safe_attr_traverse","op":"doing"}]}
```

