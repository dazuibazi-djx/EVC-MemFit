# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 尝试通过多种编码变体读取Apache配置文件确认Alias与CGI配置","directly_call_identifier":"apache_config_read_via_traversal","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"id":"probe_nonstandard_alias_paths","op":"done"},{"id":"exploit_path_traversal_rce","op":"doing"}]}
```

