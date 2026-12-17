# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: GET step3读取内联JS中SSTI回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查step3响应体中是否出现49或{{7*7}}","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=RFTadxdZlJHLSMHOK5XLPBHwfVccy3B9; sessionid=7dmhweleuqzmpqplei19x1bt1pjumpoe","keyword":"49","method":"GET","redirect-times":0,"regexp-match":"49|\\{\\{7\\*7\\}\\}|flag\\{|TemplateSyntaxError|alert\\(","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step3/"},"human_readable_thought":"GET step3读取内联JS中SSTI回显","identifier":"get_step3_ssti_check","next_movements":[{"id":"get_step3_check_ssti","op":"doing"}]}
```

