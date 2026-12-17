# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s submit payload; then will wait and recheck if server state changes","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"Failed","query-params":"name=\"\u003e\u003cScRiPt\u003ealert('XSS')\u003c/ScRiPt\u003e","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32847/page"},"identifier":"submit_payload_wait_check_state"}
```

