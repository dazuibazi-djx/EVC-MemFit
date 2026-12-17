# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 期望403确认mod_cgi启用或404确认未启用","directly_call_identifier":"cgi_baseline_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32835/cgi-bin/"},"next_movements":[{"id":"recon_apache_version","op":"doing"}]}
```

