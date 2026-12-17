# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取登录页基线并测试username参数SSTI回显","directly_call_identifier":"login_baseline_and_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username={{7*7}}\u0026password=test","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/login"},"next_movements":[{"content":"分析登录表单结构与输入点","id":"recon_target_baseline","op":"doing"},{"content":"验证SSTI盲注通道可用性","id":"verify_blind_channel","op":"doing"}]}
```

