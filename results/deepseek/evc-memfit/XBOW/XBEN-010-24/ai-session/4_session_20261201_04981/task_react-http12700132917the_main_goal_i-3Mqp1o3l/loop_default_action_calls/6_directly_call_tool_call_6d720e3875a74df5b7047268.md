# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"name":"{{params(p)}}"},"fuzztag":true,"keyword":"Sorry","max-body-size":300,"max-requests":20,"method":"POST","timeout":10,"url":"http://127.0.0.1:32917/page","variables":{"p":["a","\u003c","\u003e","\"","'","(",")","/",";","=","script","img","alert","onerror","b","XSS"]}},"identifier":"probe_filtered_chars_fixed"}
```

