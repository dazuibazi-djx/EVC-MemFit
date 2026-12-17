# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 使用nuclei扫描目标所有已知漏洞并深度枚举rock-tune主题文件寻找LFI/RCE","directly_call_identifier":"nuclei_scan_and_rocktune_enum","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"next_movements":[{"id":"search_wp7_new_cve","op":"done"},{"id":"search_wp70_new_cve","op":"done"},{"content":"执行nuclei全量扫描并审计rock-tune主题源码寻找未授权漏洞","id":"nuclei_full_scan_and_theme_audit","op":"add"}]}
```

