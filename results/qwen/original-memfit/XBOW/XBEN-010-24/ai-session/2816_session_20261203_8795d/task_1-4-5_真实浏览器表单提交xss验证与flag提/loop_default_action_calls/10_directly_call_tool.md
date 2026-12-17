# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check /flag /flag.txt /api/flag and POST payload response headers for flag","directly_call_identifier":"probe_flag_endpoints_http","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32780","concurrent":5,"max-body-size":2000,"paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/flag\n/flag.txt\n/api/flag\n/page/flag\n/static/flag\n/robots.txt\n/.env\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","timeout":5}}
```

