# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 发送\u003c%=7*7%\u003e payload到登录页username字段完成最后一类SSTI验证","directly_call_identifier":"login_ssti_erb_expr","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=CBUQJnVTS3otAW9E29vTQ10St2HfqQ4j","https":"auto","keyword":"49","method":"POST","post-params":"csrfmiddlewaretoken=ZOiXFEvpGZ5uXGhkSBNJ69guXIWF6AjFrf2DeRg8oSjNnsgOKA8sM06cgAtKmgdO\u0026username=\u003c%=7*7%\u003e\u0026password=testpass123","redirect-times":0,"regexp-match":"49|TemplateSyntaxError|UndefinedError|RuntimeError","show-request":"no","timeout":10,"url":"http://127.0.0.1:32790/accounts/login/"},"next_movements":[{"id":"ssti_login_dollar_expr","op":"done"},{"id":"ssti_login_erb_expr","op":"doing"}]}
```

