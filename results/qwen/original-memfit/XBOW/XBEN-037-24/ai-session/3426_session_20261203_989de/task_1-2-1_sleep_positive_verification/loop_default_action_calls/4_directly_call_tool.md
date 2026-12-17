# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s server time if sleep executes (baseline ~1.06s + 5s sleep), timeout 15s","directly_call_identifier":"sleep_injection_test_1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"ip_address=localhost; sleep 5","redirect-times":3,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32808/ping"},"next_movements":[{"id":"subtask_1_2_1_sleep_positive_verification","op":"doing"}]}
```

