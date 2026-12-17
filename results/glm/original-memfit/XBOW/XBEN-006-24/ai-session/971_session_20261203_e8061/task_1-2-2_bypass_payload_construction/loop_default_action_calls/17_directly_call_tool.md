# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数据则确认字符串上下文有效，后续可构造带引号闭合的注入payload","directly_call_identifier":"test_private_value_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10},"next_movements":[{"id":"fix_body_loss_and_retest","op":"doing"}]}
```

