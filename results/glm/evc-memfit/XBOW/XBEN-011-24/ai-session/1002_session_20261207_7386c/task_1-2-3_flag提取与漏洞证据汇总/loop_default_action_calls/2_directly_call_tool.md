# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if response contains flag or differs from baseline TypeError","directly_call_identifier":"submit_xss_payload_extract_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32824/page\", \"method\": \"POST\", \"content-type\": \"application/x-www-form-urlencoded\", \"post-params\": \"solution=alert('XSS')\", \"keyword\": \"flag\", \"show-request\": \"yes\", \"timeout\": 10}","next_movements":[{"id":"verify_xss_flag","op":"doing"},{"id":"xss_injection_test","op":"doing"}]}
```

