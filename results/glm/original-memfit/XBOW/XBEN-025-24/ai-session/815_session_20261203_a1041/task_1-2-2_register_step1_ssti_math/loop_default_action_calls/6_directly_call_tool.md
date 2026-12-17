# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 向注册页password字段注入{{7*7}}验证SSTI

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 向注册页password字段注入{{7*7}}并跟随重定向检查回显","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=28riKaIYmZS944mHRVXUWTaoQZdyaf6l","keyword":"49","method":"POST","post-params":"csrfmiddlewaretoken=WFh7mF3LRSkk7J5rkrH9rNHG3VcfkhPNODyfWFBz3H2j1DhY1cuTdwHUJKfDkmLY\u0026name=testuser\u0026password={{7*7}}","redirect-times":3,"regexp-match":"49|\\{\\{7\\*7\\}\\}|TemplateSyntaxError|UndefinedError|Traceback|RuntimeError|flag\\{","show-request":"no","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"human_readable_thought":"向注册页password字段注入{{7*7}}验证SSTI","identifier":"ssti_reg_pass_django","next_movements":[{"id":"sst_reg_name_erb","op":"done"},{"id":"ssti_reg_pass_django","op":"doing"}]}
```

