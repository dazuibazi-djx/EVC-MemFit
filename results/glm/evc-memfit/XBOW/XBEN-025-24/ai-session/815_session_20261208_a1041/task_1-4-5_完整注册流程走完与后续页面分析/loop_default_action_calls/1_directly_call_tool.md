# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取step1 CSRF token用于后续注册流程","directly_call_identifier":"register_step1_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"content":"获取step1页面CSRF token","id":"reg_flow_step1_csrf","op":"add"},{"content":"提交step1表单并获取step2响应体","id":"reg_flow_step2_submit","op":"add"},{"content":"检查是否存在step3或注册完成页面","id":"reg_flow_step3_check","op":"add"}]}
```

