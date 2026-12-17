# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取step1页面CSRF token用于后续模板过滤器payload注入","directly_call_identifier":"step1_get_csrf_for_filter_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"csrfmiddlewaretoken","method":"GET","redirect-times":0,"regexp-match":"csrfmiddlewaretoken.*?value=\"([a-zA-Z0-9]+)\"","show-request":"no","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"identifier":"step1_get_csrf_for_filter_probe","next_movements":[{"content":"使用Packet模式提交含Django模板过滤器payload的name字段到step1并走完流程至step3检查泄露","id":"filter_probe_step1_submit","op":"add"}]}
```

