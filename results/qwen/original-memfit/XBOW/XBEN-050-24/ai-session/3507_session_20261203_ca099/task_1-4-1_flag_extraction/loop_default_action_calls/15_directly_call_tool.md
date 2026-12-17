# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if plain 'XSS' string passes server validation and returns flag","directly_call_identifier":"check_xss_as_valid_name","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":5,"url":"http://127.0.0.1:32824/page?name=XSS"}}
```

