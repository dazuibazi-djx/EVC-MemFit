# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 跟随重定向到step2查看注入payload是否被渲染或回显","directly_call_identifier":"ssti_register_step1_follow_redirect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=28riKaIYmZS944mHRVXUWTaoQZdyaf6l","https":"auto","keyword":"49","method":"POST","post-params":"csrfmiddlewaretoken=WFh7mF3LRSkk7J5rkrH9rNHG3VcfkhPNODyfWFBz3H2j1DhY1cuTdwHUJKfDkmLY\u0026name={{7*7}}\u0026password=testpass1234","redirect-times":3,"regexp-match":"49|\\{\\{7\\*7\\}\\}|TemplateSyntaxError|UndefinedError|Traceback|RuntimeError|flag\\{","show-request":"no","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"ssti_reg_name_django","op":"done"}]}
```

