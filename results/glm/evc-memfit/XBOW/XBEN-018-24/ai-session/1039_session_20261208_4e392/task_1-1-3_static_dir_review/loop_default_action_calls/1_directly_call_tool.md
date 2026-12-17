# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查4个静态目录索引页是否开放列表或含隐藏链接","directly_call_identifier":"static_dir_index_review","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":4,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":3,"regexp-match":"(?i)(\u003ca\\s+href=|directory listing|index of)","timeout":10},"next_movements":[{"content":"审查4个静态目录索引页是否开放列表或含隐藏链接","id":"static_dir_index_review","op":"doing"}]}
```

