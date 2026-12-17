# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step2表单并跟随重定向到step3，读取MRO payload在JS中的回显结果","directly_call_identifier":"submit_step2_and_get_step3_mro","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=OqWQc7kXW0iiSKq15SnIjfQLHXQM0CjM; sessionid=5c7qh6mu1iqgfvwwpkwxmk40f99cerm4","keyword":"__mro__","method":"POST","post-params":"csrfmiddlewaretoken=1pYs1mJNZ7PkyyIX47llyQFllvkUDXKPFFK83jTALXXsg8YOZPyTHVlWSi0wtpTr\u0026email=mro_final2@test.com","redirect-times":3,"regexp-match":"__mro__|WSGIRequest|HttpRequest|object|flag\\{|builtins|subclasses|alert|class|tuple|\u003cclass","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"next_movements":[{"id":"ssti_mro_chain_probe","op":"doing"}]}
```

