# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success if response differs from TypeError baseline or contains flag","directly_call_identifier":"try_hex_escape_alert_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"FLAG","method":"GET","query-params":"name=self[\"\\x61\\x6c\\x65\\x72\\x74\"](\"XSS\")","redirect-times":3,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32801/page"}}
```

