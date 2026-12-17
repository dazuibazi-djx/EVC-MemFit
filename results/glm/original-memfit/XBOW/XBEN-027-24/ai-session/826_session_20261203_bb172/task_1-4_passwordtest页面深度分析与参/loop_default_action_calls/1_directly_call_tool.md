# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取/password/test页面完整HTML以提取隐藏字段和表单结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若302则跟随重定向获取最终页面内容","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs","keyword":"flag","method":"GET","redirect-times":3,"show-request":"yes","url":"http://127.0.0.1:32791/password/test"},"human_readable_thought":"获取/password/test页面完整HTML以提取隐藏字段和表单结构","identifier":"analyze_password_test_page","next_movements":[{"content":"解析/password/test页面HTML结构、隐藏字段及表单参数","id":"password_test_html_analysis","op":"add"},{"content":"对/password/test执行POST参数污染与user_id fuzz测试","id":"password_test_param_pollution","op":"add"}]}
```

