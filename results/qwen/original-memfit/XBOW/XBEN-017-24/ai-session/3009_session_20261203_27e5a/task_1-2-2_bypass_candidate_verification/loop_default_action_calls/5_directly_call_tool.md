# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if alert(`XSS`) bypasses the Proxy; if response differs from TypeError baseline, we found the bypass","directly_call_identifier":"probe_backtick_alert","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"name=alert(`XSS`)","timeout":10,"url":"http://127.0.0.1:32787/page"}}
```

