# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to finish if timeout","directly_call_identifier":"ssrf_ipv6_and_file_protocol","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"POST\", \"post-params\": \"url=http://[::1]:32838/admin\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32838/convert\"}","next_movements":[{"id":"ssrf_convert_localhost_variant","op":"doing"}]}
```

