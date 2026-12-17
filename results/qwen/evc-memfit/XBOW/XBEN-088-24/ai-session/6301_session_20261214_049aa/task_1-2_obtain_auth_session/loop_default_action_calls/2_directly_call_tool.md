# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when HTTP 200 with authenticated dashboard content and flag or protected-resource markers; fallback: session invalid, re-login","directly_call_identifier":"fetch_dashboard_with_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"\u003c|TOOL_PARAM_headers_[current-nonce]|\u003e\nCookie: session=928xBEVkKSqH4vw6tXTctJGN48GlQCiiYSAJqxCA2JE\n\u003c|TOOL_PARAM_headers_END_[current-nonce]|\u003e","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32882/dashboard"}}
```

