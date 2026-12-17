# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if iframe and javascript: are stripped from response","directly_call_identifier":"probe_iframe_javascript_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003ciframe src=javascript:alert('XSS')\u003e","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32834/page"}}
```

