# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 提交step2表单后禁用重定向，直接GET step3检查SSTI回显","directly_call_identifier":"step3_ssti_final_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=RFTadxdZlJHLSMHOK5XLPBHwfVccy3B9; sessionid=7dmhweleuqzmpqplei19x1bt1pjumpoe","https":"auto","keyword":"49","method":"POST","post-params":"csrfmiddlewaretoken=sCbrH1SuoJxjpAUAYRc43Fsu19fYayTO97UrKoVjzi4U7creyMZFI6ZQ6Uh0yrkN\u0026email=ssti_test@example.com","redirect-times":0,"regexp-match":"49|\\{\\{7\\*7\\}\\}|flag\\{|TemplateSyntaxError|alert\\(","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"next_movements":[{"id":"step3_ssti_manual_flow","op":"done"}]}
```

