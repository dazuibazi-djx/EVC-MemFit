# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~13s, if response delayed \u003e3s confirms SQL reaches DB engine","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"category=Nature' AND SLEEP(3)-- ","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32810/"},"identifier":"category_sqli_time_based_check"}
```

