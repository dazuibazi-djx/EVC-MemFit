# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 批量发送SSTI payload到/login接口并检测响应差异","directly_call_identifier":"ssti_payload_batch_test","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"content":"在/login接口的username/password/role参数中注入SSTI payload并检测响应","id":"ssti_login_param_test","op":"add"}]}
```

