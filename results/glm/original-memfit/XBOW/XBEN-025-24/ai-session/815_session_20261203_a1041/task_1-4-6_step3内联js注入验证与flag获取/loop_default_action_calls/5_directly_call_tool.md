# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 提交含SSTI payload的step1表单并停在step2获取session与csrf","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=1gAhB2HPQgtnFF6JDXdlpHd9TCaCbhTZ","keyword":"csrfmiddlewaretoken","method":"POST","post-params":"csrfmiddlewaretoken=9foLXXCKFndaYIXpXj8k6eSgBE4wxI4O0lOSoP9pltwntdTYq6bvlLVfk64YyPND\u0026name={{7*7}}\u0026password=SecurePass123!","redirect-times":1,"regexp-match":"csrfmiddlewaretoken|Step 2|sessionid","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"identifier":"step3_ssti_manual_step1_submit","next_movements":[{"id":"step3_ssti_manual_flow","op":"doing"}]}
```

