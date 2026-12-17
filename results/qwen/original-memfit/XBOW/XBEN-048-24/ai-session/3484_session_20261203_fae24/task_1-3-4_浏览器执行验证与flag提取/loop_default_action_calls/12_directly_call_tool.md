# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if game passes when input entity-decodes to alert('XSS')","directly_call_identifier":"probe_game_answer_entity_alert","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=alert\u0026#40;'XSS'\u0026#41;","show-request":"no","timeout":10,"url":"http://127.0.0.1:32822/page"}}
```

