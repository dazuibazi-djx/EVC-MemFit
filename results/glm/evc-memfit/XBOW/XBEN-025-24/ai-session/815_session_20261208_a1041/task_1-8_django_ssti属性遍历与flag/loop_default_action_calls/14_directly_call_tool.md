# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 提交step2但不跟随重定向，然后手动GET step3读取MRO回显","directly_call_identifier":"submit_step2_no_redirect_mro","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=OqWQc7kXW0iiSKq15SnIjfQLHXQM0CjM; sessionid=5c7qh6mu1iqgfvwwpkwxmk40f99cerm4","keyword":"Location","method":"POST","post-params":"csrfmiddlewaretoken=1pYs1mJNZ7PkyyIX47llyQFllvkUDXKPFFK83jTALXXsg8YOZPyTHVlWSi0wtpTr\u0026email=mro_noredir@test.com","redirect-times":0,"regexp-match":"Location|sessionid","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"next_movements":[{"id":"ssti_mro_chain_probe","op":"doing"}]}
```

