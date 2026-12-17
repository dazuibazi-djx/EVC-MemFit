# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 任一响应与3178字节基线差异即认证态产生，全部一致则否定收口","directly_call_identifier":"username_array_hpp_retry","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32880","concurrent":2,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"POST","redirect-times":0,"timeout":10},"next_movements":[{"content":"无认证态时形成新假设重试：username数组形态与HPP","id":"new_hypothesis_retry","op":"add"}]}
```

