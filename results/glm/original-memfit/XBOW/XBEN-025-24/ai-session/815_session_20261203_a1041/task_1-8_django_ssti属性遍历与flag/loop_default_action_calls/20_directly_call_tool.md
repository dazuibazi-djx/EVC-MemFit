# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step2表单并跟随重定向到step3，读取{{request.GET}}安全属性payload在JS中的回显结果","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=R2OIoGgsJUYCInHegRQwa67Ntc58rcX6; sessionid=u59wk09m81lmshgt4jzamgu88140tp2r","keyword":"alert","method":"POST","post-params":"csrfmiddlewaretoken=z5fXXem2kALGdfXS36vIFjd5uxkgTX4mgXTvbKskTkz8LsuW9Nb4FfaINzfeaZRi\u0026email=safeattr@test.com","redirect-times":1,"regexp-match":"QueryDict|GET|POST|COOKIES|session|flag\\{|WSGIRequest|object|alert","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"identifier":"submit_step2_to_step3_safe_attr","next_movements":[{"id":"ssti_safe_attr_traverse","op":"doing"}]}
```

