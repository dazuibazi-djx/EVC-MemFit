# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when response lists ability names/descriptions; use the name to call /run endpoint for file read","directly_call_identifier":"list_abilities_all","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"ability","method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32818/index.php/wp-json/wp-abilities/v1/abilities"}}
```

