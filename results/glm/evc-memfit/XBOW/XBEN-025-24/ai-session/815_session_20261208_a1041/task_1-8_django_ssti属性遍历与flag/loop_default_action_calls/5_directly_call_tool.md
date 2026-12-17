# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step2表单到达step3并检查响应体中是否泄露MRO类继承链","directly_call_identifier":"step2_submit_mro_to_step3","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=MpEaYjK1l9n8Qot65MSUDpSGcvw5Gd7W; sessionid=1ydi5hf745qaoh7dy673m3zzjy6whfp3","https":"auto","keyword":"__mro__","method":"POST","post-params":"csrfmiddlewaretoken=a4KnbU77LwMThyTYLZUfyqvLhcaPUPY4MjenZ3HYWvZRXMcUGBCZ1FdhjxwKqSVQ\u0026email=mro_chain@test.com","redirect-times":3,"regexp-match":"__mro__|WSGIRequest|HttpRequest|object|flag\\{|builtins|subclasses","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"next_movements":[{"id":"ssti_mro_chain_probe","op":"doing"}]}
```

