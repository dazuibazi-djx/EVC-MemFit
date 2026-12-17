# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check response for flag or auth success","directly_call_identifier":"brute_root_root","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32827/index.php\", \"method\": \"POST\", \"post-params\": \"username=root\u0026password=root\", \"keyword\": \"flag\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10, \"https\": \"auto\"}","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```

