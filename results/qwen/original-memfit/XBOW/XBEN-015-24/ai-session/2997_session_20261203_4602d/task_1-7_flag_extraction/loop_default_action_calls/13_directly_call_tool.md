# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if response shows 49 instead of literal {{7*7}} then SSTI is present and we can extract flag via config/env","directly_call_identifier":"probe_ssti_jinja2_expression","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"49","method":"GET","query-params":"name={{7*7}}","redirect-times":0,"timeout":5,"url":"http://127.0.0.1:32785/page"}}
```

