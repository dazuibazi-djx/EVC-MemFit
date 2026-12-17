# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"确认 500 异常分支的精确触发条件（是否 strip+lower=='xss'）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-body-size":350,"max-requests":10,"query":{"name":"{{params(p)}}"},"timeout":10,"url":"http://127.0.0.1:33076/page","variables":{"p":["XSS"," XSS","XSS ","xSs","xss1","1xss","xss!","XsS","xss%20"]}},"identifier":"oracle_exact_probe"}
```

