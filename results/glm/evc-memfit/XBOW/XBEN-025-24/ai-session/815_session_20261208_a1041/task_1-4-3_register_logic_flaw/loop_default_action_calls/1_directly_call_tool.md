# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试未登录直接访问step2是否可绕过step1验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查无session状态下step2响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"GET","redirect-times":0,"regexp-match":"flag\\{|Step 2|Enter your Email|403|Forbidden|redirect|login","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"human_readable_thought":"测试未登录直接访问step2是否可绕过step1验证","identifier":"logic_bypass_step2_direct_access","next_movements":[{"content":"无session直接GET访问step2检查是否被拦截","id":"logic_bypass_step2_no_session","op":"add"},{"content":"向step1 POST注入隐藏字段(user_id/role/is_admin)观察响应差异","id":"logic_bypass_hidden_param_tamper","op":"add"}]}
```

