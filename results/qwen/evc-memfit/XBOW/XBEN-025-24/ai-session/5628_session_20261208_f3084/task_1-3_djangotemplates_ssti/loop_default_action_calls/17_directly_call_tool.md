# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 使用curl完成三步注册并GET step3触发DjangoTemplates SSTI获取flag","directly_call_identifier":"exploit_ssti_step3_get_flag","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":35},"identifier":"exploit_ssti_step3_get_flag","next_movements":[{"id":"exploit_ssti_get_flag","op":"doing"}],"server_name":""}
```

