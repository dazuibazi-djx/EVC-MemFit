# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 搜索WP 7.0未授权RCE/LFI漏洞并扫描非标准路径获取FLAG","directly_call_identifier":"search_wp70_cve_and_deep_path_scan","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"id":"test_batch_v1_and_export","op":"done"},{"content":"搜索WordPress 7.0最新未授权RCE/LFI CVE，验证是否存在新攻击面","id":"search_wp70_new_cve","op":"add"},{"content":"深度扫描非标准路径及隐藏文件获取FLAG","id":"deep_flag_path_scan","op":"add"}]}
```

