# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 获取step1 CSRF并注入{{request.GET}}安全属性payload提交至step1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"csrfmiddlewaretoken","method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"identifier":"ssti_safe_attr_get_step1"}
```

