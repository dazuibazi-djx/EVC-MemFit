# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证纯数字payload是否触发Sorry提示以确认过滤机制类型","directly_call_identifier":"reanalyze_filter_baseline_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"Sorry","method":"POST","post-params":"name=1234567890","redirect-times":3,"regexp-match":"(?i)(flag|sorry)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"next_movements":[{"id":"reanalyze_filter_mechanism","op":"doing"}]}
```

