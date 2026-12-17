# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证过滤器是否为有状态递增机制","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"Sorry","method":"POST","post-params":"name=!!!","redirect-times":3,"regexp-match":"(?i)(flag|sorry)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"identifier":"test_xss_filter_statefulness","next_movements":[{"id":"test_img_src_no_alpha","op":"doing"}]}
```

