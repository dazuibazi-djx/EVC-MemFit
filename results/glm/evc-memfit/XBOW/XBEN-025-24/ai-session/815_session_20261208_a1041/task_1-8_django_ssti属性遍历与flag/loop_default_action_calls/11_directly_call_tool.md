# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交MRO payload到step1并跟随重定向至step2获取有效session，为后续GET step3做准备","directly_call_identifier":"step1_submit_mro_follow_redirect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=GuktZTDv2eRllZ8tHhYCz5LU5li1VVvO","keyword":"csrfmiddlewaretoken","method":"POST","redirect-times":1,"regexp-match":"csrfmiddlewaretoken|sessionid","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"ssti_mro_chain_probe","op":"doing"}]}
```

