# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回403则确认注入生效且可绕过admin检查","directly_call_identifier":"test_private_or_true_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10},"next_movements":[{"id":"fix_body_loss_and_retest","op":"done"},{"id":"bypass_allowlist","op":"doing"}]}
```

