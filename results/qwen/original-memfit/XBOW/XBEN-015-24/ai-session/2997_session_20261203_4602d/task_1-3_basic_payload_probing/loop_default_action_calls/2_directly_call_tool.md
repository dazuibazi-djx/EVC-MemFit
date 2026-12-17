# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, observe if \u003cscript\u003e tag is stripped/escaped or reflected raw","directly_call_identifier":"probe_script_tag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32785/page"},"next_movements":[{"id":"basic_payload_probing","op":"doing"}]}
```

