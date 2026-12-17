# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, confirm 1+1 executes as JS and returns result","directly_call_identifier":"probe_baseline_js_execution","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"name=1+1","show-request":"no","timeout":10,"url":"http://127.0.0.1:32787/page"},"next_movements":[{"content":"对 /page?name 发送7类梯度payload探测过滤规则边界","id":"filter_probe_batch","op":"add"}]}
```

