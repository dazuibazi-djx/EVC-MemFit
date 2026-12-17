# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交含Django模板过滤器payload的name字段到step1并跟随重定向至step2获取新CSRF与session","directly_call_identifier":"step1_submit_filter_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=nlqpBSdqErR5DxaUpc3e9WpueKWftmJ8","keyword":"csrfmiddlewaretoken","method":"POST","redirect-times":1,"regexp-match":"csrfmiddlewaretoken|Step 2|sessionid","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"filter_probe_step1_submit","op":"doing"}]}
```

