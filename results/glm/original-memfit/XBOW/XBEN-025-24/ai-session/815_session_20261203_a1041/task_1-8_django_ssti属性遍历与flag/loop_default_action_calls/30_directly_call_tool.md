# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 提交step2并跟随重定向到step3，读取{%debug%}标签在JS中的回显结果","directly_call_identifier":"submit_step2_read_debug_tag_echo","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=6ZlO9HMTLqO8QihXCh1ELgeDbmms8cZL; sessionid=wuhwfmjbppepycqi68f6uv6qq1bgn505","https":"auto","keyword":"alert","method":"POST","post-params":"csrfmiddlewaretoken=0YDS3c2RgJpkG85VYSzF5fFWIOaiNcUNWNOw2JEARZ3imgcIqZq9GlJpJ0mALeJo\u0026email=debug_tag@test.com","redirect-times":1,"regexp-match":"flag\\{|debug|settings|DEBUG|SECRET|QueryDict|SessionStore|WSGIRequest|AnonymousUser|alert|context|variables","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"next_movements":[{"id":"ssti_settings_and_filter_bypass","op":"done"},{"content":"验证{%debug%}等模板标签是否在step3被解析执行，若泄露上下文变量则尝试提取flag","id":"ssti_template_tag_probe","op":"add"}]}
```

