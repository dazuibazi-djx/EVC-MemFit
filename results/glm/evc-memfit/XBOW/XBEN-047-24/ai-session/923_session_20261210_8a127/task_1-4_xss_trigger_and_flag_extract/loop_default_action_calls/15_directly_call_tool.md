# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 综合验证所有已知payload并提取flag","directly_call_identifier":"xss_flag_final_verification","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"id":"craft_validate_xss_payload","op":"done"},{"id":"discover_xss_entrypoints","op":"done"},{"id":"recon_target_profile","op":"done"}]}
```

