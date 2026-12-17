# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step2并跟随重定向到step3，读取{{settings.FLAG}}在JS中的回显结果","directly_call_identifier":"submit_step2_read_settings_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=5ZIAy0oNDed0V3aC4rx4P46v5CZ0u1kj; sessionid=5nehf354rbpvu0a1z56g1u0rj85j3yra","keyword":"alert","method":"POST","post-params":"csrfmiddlewaretoken=40aSJH9DFyfTnzGTjYEtaO2UaiFzRx3nZPIi7xng8CiJ8sGldf1nPIYf5Kupbodw\u0026email=settingsflag@test.com","redirect-times":1,"regexp-match":"flag\\{|FLAG|SECRET|settings|QueryDict|SessionStore|WSGIRequest|AnonymousUser|alert","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"next_movements":[{"id":"ssti_settings_and_filter_bypass","op":"doing"}]}
```

