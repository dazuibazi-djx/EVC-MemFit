# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 提交含{{7*7}}的name字段并跟随重定向到step3检查49回显","directly_call_identifier":"step3_ssti_math_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=MhKxUDpLDQDxTw93inybaEeCGZP1xYXU","keyword":"49","method":"POST","post-params":"csrfmiddlewaretoken=9ivSIrfJJ8QqdaY7DxhRaZ8HoAh1bRqbLp5fsUukcOjNWwX0LKFSatc9UpWSyFdV\u0026name={{7*7}}\u0026password=SecurePass123!","redirect-times":3,"regexp-match":"49|\\{\\{7\\*7\\}\\}|flag\\{|TemplateSyntaxError","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"step3_ssti_xss_exploit","op":"doing"}]}
```

