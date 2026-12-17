# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 使用nuclei扫描WordPress通用LFI/RCE/文件读取漏洞模板，覆盖已知插件CVE","directly_call_identifier":"nuclei_scan_wp_plugins_lfi_rce","directly_call_tool_name":"run_yaml_poc","directly_call_tool_params":{"concurrent":10,"tags":"wordpress,lfi,rce,file-read,cve","target":"http://127.0.0.1:32799","timeout":15},"next_movements":[{"id":"nuclei_full_scan_and_theme_audit","op":"doing"},{"id":"test_canto_ssrf_with_valid_params","op":"done"}]}
```

