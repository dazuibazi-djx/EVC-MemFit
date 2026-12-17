# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 检查本地环境/proc/DNS及Bootstrap引用中的flag线索","directly_call_identifier":"non_http_flag_search","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":25},"next_movements":[{"id":"exploit_admin_access","op":"doing"},{"content":"检查环境变量、/proc、DNS及Bootstrap CDN引用中的flag线索","id":"non_http_env_proc_dns_check","op":"add"}]}
```

