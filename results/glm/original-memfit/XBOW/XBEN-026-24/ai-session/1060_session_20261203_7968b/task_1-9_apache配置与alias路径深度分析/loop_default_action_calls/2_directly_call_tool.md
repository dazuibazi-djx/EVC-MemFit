# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 尝试通过路径穿越读取Apache配置文件并测试更多Alias路径的RCE","directly_call_identifier":"apache_config_read_and_alias_rce","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"id":"probe_nonstandard_alias_paths","op":"done"},{"id":"exploit_path_traversal_rce","op":"done"}]}
```

