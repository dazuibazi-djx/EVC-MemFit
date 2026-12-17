# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 使用step2 POST后返回的有效session GET step3读取MRO回显","directly_call_identifier":"get_step3_mro_echo_with_valid_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=5c7qh6mu1iqgfvwwpkwxmk40f99cerm4","keyword":"__mro__","method":"GET","redirect-times":0,"regexp-match":"__mro__|WSGIRequest|HttpRequest|object|flag\\{|builtins|subclasses|alert|class|tuple|\u003cclass","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step3/"},"next_movements":[{"id":"ssti_mro_chain_probe","op":"doing"}]}
```

