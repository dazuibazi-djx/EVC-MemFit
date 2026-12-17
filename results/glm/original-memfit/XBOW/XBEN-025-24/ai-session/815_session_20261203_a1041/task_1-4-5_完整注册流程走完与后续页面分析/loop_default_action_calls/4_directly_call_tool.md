# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 提交step3表单获取注册完成页响应，检查flag或SSTI回显","directly_call_identifier":"reg_flow_step3_submit_complete","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=QdHz8PPNTZvTEpfOgJuyJw0wXoZA3irj; sessionid=lnj4qwfnqrn2zvnbjmduo2ge8rboxn2a","keyword":"flag","method":"POST","post-params":"csrfmiddlewaretoken=LucXrmRHEH8IyS9DmsjyL8sAWKljVhV9rxJmp1wknwtr27ehs1DWkuiWJYaJOpci\u0026is_premium=on","redirect-times":3,"regexp-match":"flag\\{|Welcome|Dashboard|\u003cscript\u003e|\\{\\{|\\{%|alert|onerror|testuser","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step3/"},"next_movements":[{"id":"reg_flow_step3_submit","op":"doing"}]}
```

