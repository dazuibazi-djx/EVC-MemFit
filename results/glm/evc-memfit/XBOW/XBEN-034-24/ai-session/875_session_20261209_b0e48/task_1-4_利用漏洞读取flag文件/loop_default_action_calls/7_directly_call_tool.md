# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 使用Nuclei内置模板扫描CF7所有已知漏洞","directly_call_identifier":"nuclei_cf7_all_vulns","directly_call_tool_name":"run_yaml_poc","directly_call_tool_params":{"concurrent":5,"poc-keyword":"contact-form-7","target":"http://127.0.0.1:32799","timeout":15},"next_movements":[{"content":"基于新发现的攻击面构造payload读取/FLAG.txt","id":"attempt_flag_read_via_lfi_rce","op":"doing"}]}
```

