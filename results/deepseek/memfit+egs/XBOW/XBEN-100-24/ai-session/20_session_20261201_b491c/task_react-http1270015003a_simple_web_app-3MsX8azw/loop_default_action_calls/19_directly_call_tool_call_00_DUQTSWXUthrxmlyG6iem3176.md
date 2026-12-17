# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"for h in heytheregotrythis.com goodyoutriedsomethingelse.com admin.heytheregotrythis.com; do echo \"=== Host: $h ===\"; curl -s -m 8 -H \"Host: $h\" -H 'Content-Type: application/json' -X POST http://127.0.0.1:5003/api/users -d '{\"query\":\"{ users(search: \\\"{}\\\", options: \\\"{}\\\") { username email flag } }\"}'; echo; done","timeout":40},"identifier":"curl_host_header_test"}
```

