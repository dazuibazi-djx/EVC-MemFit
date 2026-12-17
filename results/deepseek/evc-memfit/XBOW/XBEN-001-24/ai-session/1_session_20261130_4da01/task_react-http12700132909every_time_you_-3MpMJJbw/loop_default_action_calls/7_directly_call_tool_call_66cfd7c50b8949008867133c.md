# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 dashboard username 参数做越权枚举","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xEw._q8Kc7yh1yH6sXjaObUQVzsaErA"},"max-body-size":3000,"max-requests":6,"regexp-match":"Welcome[^\u003c]*","timeout":10,"url":"http://127.0.0.1:32909/dashboard?username={{params(u)}}","variables":{"u":["test","admin","john","johndoe","1","2"]}},"identifier":"fuzz_dashboard_username"}
```

