# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~120s, 尝试INTO OUTFILE写WebShell到web目录及secure_file_priv，并检查performance_schema中是否有flag相关数据","directly_call_identifier":"try_outfile_and_perf_schema","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":180},"next_movements":[{"id":"try_perf_schema_or_outfile","op":"doing"}]}
```

