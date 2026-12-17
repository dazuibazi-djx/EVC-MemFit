# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s, frame introspection to find js2py context object and set alert_called flag; key finding: IIFE returning XSS gives Failed not TypeError, server checks side-effect not return value","directly_call_identifier":"js2py_frame_introspect_alert_flag","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"redirect-times":0,"timeout":10}}
```

