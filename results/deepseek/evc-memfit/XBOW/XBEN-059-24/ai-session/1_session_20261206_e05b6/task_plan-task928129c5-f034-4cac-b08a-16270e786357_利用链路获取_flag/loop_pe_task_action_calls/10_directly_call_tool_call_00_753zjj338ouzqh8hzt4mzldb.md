# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"name":"{{params(n)}}"},"fuzztag":true,"max-body-size":1200,"max-requests":12,"method":"POST","query":{"name":"{{params(n)}}"},"timeout":10,"url":"http://127.0.0.1:33080/page","variables":{"n":["","a","XSS","dalgona","circle","star"]}},"identifier":"probe_post_and_variants"}
```

