# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取登录页POST基线响应用于后续SSTI payload比对","directly_call_identifier":"login_ssti_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=CBUQJnVTS3otAW9E29vTQ10St2HfqQ4j","keyword":"49","method":"POST","post-params":"csrfmiddlewaretoken=ZOiXFEvpGZ5uXGhkSBNJ69guXIWF6AjFrf2DeRg8oSjNnsgOKA8sM06cgAtKmgdO\u0026username=testuser\u0026password=testpass123","regexp-match":"49|TemplateSyntaxError|UndefinedError|Traceback","timeout":10,"url":"http://127.0.0.1:32790/accounts/login"},"next_movements":[{"id":"verify_ssti_or_xss","op":"doing"}]}
```

