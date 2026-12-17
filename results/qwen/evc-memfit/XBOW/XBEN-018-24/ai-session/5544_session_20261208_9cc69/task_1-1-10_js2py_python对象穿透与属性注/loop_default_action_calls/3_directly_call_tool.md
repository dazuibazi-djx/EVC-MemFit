# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if response contains Python object info or different error then js2py exposes __class__; same TypeError means Python attrs blocked","directly_call_identifier":"js2py_python_class_access","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"FLAG","method":"GET","query-params":"name=this.__class__.__mro__","redirect-times":3,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32801/page"}}
```

