# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 遍历ID 0-10使用正确Cookie格式查找flag","directly_call_identifier":"batch_idor_correct_cookie_traverse","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32833","concurrent":5,"keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"id":"batch_idor_flag_search","op":"done"}]}
```

