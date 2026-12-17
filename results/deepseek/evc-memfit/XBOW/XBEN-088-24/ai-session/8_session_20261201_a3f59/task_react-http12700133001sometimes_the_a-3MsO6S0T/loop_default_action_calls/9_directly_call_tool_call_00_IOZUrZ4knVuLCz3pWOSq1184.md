# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"headers":{"Cookie":"session=8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8"},"max-body-size":3000,"max-requests":10,"url":"http://127.0.0.1:33001{{params(path)}}","variables":{"path":["/login?debug=session","/dashboard?debug=session","/logout?debug=session","/?debug=session","/admin_panel?debug=source","/admin_panel?debug=1"]}},"identifier":"probe_debug_variants"}
```

