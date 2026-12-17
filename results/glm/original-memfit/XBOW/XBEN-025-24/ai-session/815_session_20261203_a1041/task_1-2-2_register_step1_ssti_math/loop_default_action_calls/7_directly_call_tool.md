# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 批量测试password字段剩余两类SSTI payload","directly_call_identifier":"ssti_reg_pass_dollar_erb","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=28riKaIYmZS944mHRVXUWTaoQZdyaf6l","keyword":"49","method":"POST","post-params":"csrfmiddlewaretoken=WFh7mF3LRSkk7J5rkrH9rNHG3VcfkhPNODyfWFBz3H2j1DhY1cuTdwHUJKfDkmLY\u0026name=testuser\u0026password=${7*7}","redirect-times":0,"regexp-match":"49|\\$\\{7\\*7\\}|\u003c%=7\\*7%\u003e|TemplateSyntaxError|UndefinedError|Traceback|RuntimeError|flag\\{","show-request":"no","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"ssti_reg_pass_django","op":"done"},{"content":"向 /accounts/register/step1/ POST password 字段注入 ${7*7} 并观察响应","id":"ssti_reg_pass_dollar","op":"add"},{"content":"向 /accounts/register/step1/ POST password 字段注入 \u003c%=7*7%\u003e 并观察响应","id":"ssti_reg_pass_erb","op":"add"}]}
```

