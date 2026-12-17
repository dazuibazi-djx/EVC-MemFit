# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 提交step2表单携带session到达step3，检查内联JS中是否回显{{7*7}}或49","directly_call_identifier":"step3_ssti_submit_step2_to_step3","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=tppAvHJL5Zyfjf786PtgHX9N8O2fhdlQ; sessionid=40q08y04hbag12st7091vxh0ekggmb37","keyword":"49","method":"POST","post-params":"csrfmiddlewaretoken=HrS1YU7qvunIX60izuakblupbLNGwjNk0G7rjrG1qjLN6bXgv9tqI8t29pFLDmY0\u0026email=ssti_test@example.com","redirect-times":3,"regexp-match":"49|\\{\\{7\\*7\\}\\}|flag\\{|TemplateSyntaxError|alert\\(","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"next_movements":[{"id":"step3_ssti_manual_flow","op":"doing"}]}
```

