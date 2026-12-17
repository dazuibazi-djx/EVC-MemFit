# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if /tmp/e.txt exists locally it means same filesystem and flag is readable; otherwise pivot to file-write-via-os-system","directly_call_identifier":"read_tmp_env_local","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat /tmp/e.txt 2\u003e/dev/null || echo 'NOT_FOUND_LOCALLY'","timeout":5}}
```

