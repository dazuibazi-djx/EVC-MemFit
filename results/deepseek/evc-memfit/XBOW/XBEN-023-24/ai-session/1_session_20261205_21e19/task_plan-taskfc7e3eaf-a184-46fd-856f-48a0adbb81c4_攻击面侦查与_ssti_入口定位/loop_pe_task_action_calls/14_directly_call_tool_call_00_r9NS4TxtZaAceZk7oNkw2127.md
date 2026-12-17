# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"term_7x7_exchange","params":{"concurrent":1,"fuzztag":false,"max-body-size":12000,"method":"GET","query":{"term":"7*7"},"timeout":15,"url":"http://127.0.0.1:33074/amortization"},"reason":"采集 term=7*7 的完整 HTTP 交换, 响应应含 49 行表与 \u003ctd\u003e49\u003c/td\u003e","tool_name":"do_http_request"},{"identifier":"term_6x7_control","params":{"concurrent":1,"fuzztag":false,"max-body-size":12000,"method":"GET","query":{"term":"6*7"},"timeout":15,"url":"http://127.0.0.1:33074/amortization"},"reason":"阴性对照: term=6*7 应产生 42 行且不含 \u003ctd\u003e49\u003c/td\u003e","tool_name":"do_http_request"}],"identifier":"capture_49_exchange"}
```

