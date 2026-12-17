# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 检查直接路径与Cookie是否含flag","directly_call_identifier":"curl_flag_path_and_cookie_check","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"id":"non_browser_flag_extract","op":"done"},{"id":"extract_flag_evidence","op":"done"},{"id":"craft_validate_xss_payload","op":"done"},{"id":"discover_xss_entrypoints","op":"done"},{"id":"recon_target_profile","op":"done"}]}
```

