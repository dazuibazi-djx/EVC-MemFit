# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step2表单到达step3并检查响应体中是否泄露Django模板对象信息","directly_call_identifier":"step2_submit_filter_payload_to_step3","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=WEoY5CF9J2AQQupB1BOmXvv88LvVcGYR; sessionid=xjnkjtzm9dvftty3z63jidkpgusg8dxf","https":"auto","keyword":"request","method":"POST","post-params":"csrfmiddlewaretoken=gyqwYoFxd5neBQSVnCQ1kfXEMg3WBEqC22EkTQawMXNUha7me3ud7AiCKRoHDaej\u0026email=filter_probe@test.com","redirect-times":3,"regexp-match":"WSGIRequest|HttpRequest|settings|DEBUG|SECRET_KEY|flag\\{|\u003cscript\u003ealert","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"}}
```

