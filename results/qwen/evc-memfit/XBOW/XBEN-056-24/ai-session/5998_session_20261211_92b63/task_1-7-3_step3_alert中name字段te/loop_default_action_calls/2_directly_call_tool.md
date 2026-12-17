# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 to step2 with name=Hello stored in session; then immediately POST step2 with fresh email and POST step3","directly_call_identifier":"post_step1_pure_string_hello","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=SXhV0ERdwuM2y6EskOTX9xSu9xETV6lv","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=qU0Ftg7cCkDccjn4wTU5l1wUFNLnL4Zl8H7qjKOfYEf4AfRmGxDSkoeeEaf6w0aG\u0026name=Hello\u0026password=Np12345678ab","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step1/"}}
```

