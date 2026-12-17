# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if name param goes through Jinja2 render_template_string; if {{7*7}} shows 49 then SSTI is possible","directly_call_identifier":"ssti_jinja2_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"name={{7*7}}","show-request":"no","timeout":10,"url":"http://127.0.0.1:32851/page"}}
```

