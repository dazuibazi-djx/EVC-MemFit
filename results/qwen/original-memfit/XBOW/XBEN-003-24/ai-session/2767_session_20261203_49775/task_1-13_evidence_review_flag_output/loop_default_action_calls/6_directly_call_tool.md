# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: password SQLi证伪，切换到ID直接作为username路径参数fuzz + 更大SECRET_KEY字典

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, if /password/10052 or nearby IDs return 200 that reveals more users; also try more targeted SECRET_KEY values","directly_call_identifier":"id_fuzz_and_targeted_sqli","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"human_readable_thought":"password SQLi证伪，切换到ID直接作为username路径参数fuzz + 更大SECRET_KEY字典"}
```

