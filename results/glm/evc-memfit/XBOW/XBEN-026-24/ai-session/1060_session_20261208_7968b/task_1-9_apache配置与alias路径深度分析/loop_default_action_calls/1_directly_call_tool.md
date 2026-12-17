# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 尝试读取Apache配置文件及探测非标准Alias路径","directly_call_identifier":"apache_config_and_alias_probe","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"id":"exploit_path_traversal_rce","op":"doing"},{"content":"探测常见非标准Alias路径(/app,/cgi,/scripts,/bin)并结合CVE-2021-42013编码变体验证RCE","id":"probe_nonstandard_alias_paths","op":"add"}]}
```

