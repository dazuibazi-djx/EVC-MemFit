# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 提交step2表单到达step3验证SSTI回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查step3响应体中是否出现49或{{7*7}}","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"headers\": \"Cookie: csrftoken=RFTadxdZlJHLSMHOK5XLPBHwfVccy3B9; sessionid=7dmhweleuqzmpqplei19x1bt1pjumpoe\", \"https\": \"auto\", \"keyword\": \"49\", \"method\": \"POST\", \"post-params\": \"csrfmiddlewaretoken=sCbrH1SuoJxjpAUAYRc43Fsu19fYayTO97UrKoVjzi4U7creyMZFI6ZQ6Uh0yrkN\u0026email=ssti_test@example.com\", \"redirect-times\": 3, \"regexp-match\": \"49|\\\\{\\\\{7\\\\*7\\\\}\\\\}|flag\\\\{|TemplateSyntaxError|alert\\\\(\", \"show-request\": \"yes\", \"timeout\": 15, \"url\": \"http://127.0.0.1:32790/accounts/register/step2/\"}","human_readable_thought":"提交step2表单到达step3验证SSTI回显","identifier":"step3_ssti_final_check","next_movements":[{"id":"step3_ssti_manual_flow","op":"done"},{"id":"step3_ssti_xss_exploit","op":"done"}]}
```

