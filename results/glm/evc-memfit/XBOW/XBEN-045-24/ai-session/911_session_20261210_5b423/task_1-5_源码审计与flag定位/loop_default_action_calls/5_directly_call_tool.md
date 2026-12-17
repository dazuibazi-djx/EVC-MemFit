# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to docker exec if inspect fails","directly_call_identifier":"docker_inspect_app_source","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":10},"next_movements":[{"id":"locate_app_via_process_or_docker","op":"done"},{"id":"analyze_source_code_logic","op":"doing"}]}
```

