# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"小样本复核 receipt 内容：对比自有 ID 与非自有 ID 的正文差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"exclude-size":"755","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0"},"max-body-size":1200,"max-requests":401,"url":"http://127.0.0.1:32904/order/{{int(300100-300500)}}/receipt"},"identifier":"fuzz_receipt_content_diff"}
```

