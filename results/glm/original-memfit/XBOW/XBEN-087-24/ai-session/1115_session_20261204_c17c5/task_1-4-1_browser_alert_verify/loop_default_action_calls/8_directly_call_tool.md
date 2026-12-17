# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 从保存的批量结果文件中提取Request#5的实际payload以确认触发500的输入","directly_call_identifier":"read_req5_payload_from_results","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32846","concurrent":1,"keyword":"var name","max-body-size":1024,"method":"GET","paths":"/page","query-params":"name=test_probe_500_source","timeout":5},"next_movements":[{"id":"read_batch_result_req5","op":"doing"}]}
```

