# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step2并跟随重定向到step3，读取{{request.COOKIES}}在JS中的回显结果","directly_call_identifier":"submit_step2_read_cookies_echo","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=a6RmL8RQwcwsbDarjFxVg1NdnahWX7jt; sessionid=1wsihnm4p2oos5668pfg38x0azvawt58","https":"auto","keyword":"alert","method":"POST","post-params":"csrfmiddlewaretoken=lExLuOLfFyVEwMb5Sn3GxCxVY0otSR1vlAeX5MsV1AhWxfbm1SqrDtaYb0vfFOaO\u0026email=cookies_test@test.com","redirect-times":1,"regexp-match":"flag\\{|csrftoken|sessionid|COOKIES|QueryDict|SessionStore|WSGIRequest|AnonymousUser|alert","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"next_movements":[{"id":"ssti_settings_and_filter_bypass","op":"doing"}]}
```

