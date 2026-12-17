# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测HTML注释中泄露的debug=session参数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if ?debug=session param reveals session data or admin access on /wifi_settings","directly_call_identifier":"try_debug_session_param","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=CLmFRyUkrb_NbJRdpf5Waj-PE1mW5823pobzuqYGk_E","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32779/wifi_settings?debug=session"},"human_readable_thought":"探测HTML注释中泄露的debug=session参数"}
```

