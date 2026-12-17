# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 扫描WP核心LFI/RCE及通用文件读取漏洞","directly_call_identifier":"nuclei_wp_core_lfi_rce","directly_call_tool_name":"run_yaml_poc","directly_call_tool_params":{"concurrent":5,"poc-keyword":"wordpress lfi rce file-read","target":"http://127.0.0.1:32799","timeout":15},"next_movements":[{"id":"attempt_flag_read_via_lfi_rce","op":"done"}]}
```

