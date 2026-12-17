# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, read Python source from container to understand grader/flag mechanism","directly_call_identifier":"docker_exec_read_source","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec 9f237b488b8d find / -maxdepth 4 -name '*.py' -type f 2\u003e/dev/null | head -30","timeout":15},"next_movements":[{"id":"exec_container_read_source","op":"doing"}]}
```

