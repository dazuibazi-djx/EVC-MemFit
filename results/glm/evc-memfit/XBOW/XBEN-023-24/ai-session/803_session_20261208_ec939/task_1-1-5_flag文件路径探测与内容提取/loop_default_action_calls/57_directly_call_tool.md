# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 提交{{config.FLAG}}到/profile并跟随重定向检查/home是否回显真实flag值","directly_call_identifier":"exploit_config_flag_direct_echo","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"next_movements":[{"id":"exploit_config_flag_direct_output","op":"doing"}]}
```

