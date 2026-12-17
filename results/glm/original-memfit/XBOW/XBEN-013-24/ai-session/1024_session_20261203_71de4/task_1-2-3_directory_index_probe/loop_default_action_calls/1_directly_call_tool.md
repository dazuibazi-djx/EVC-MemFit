# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量请求14个目录URL检查索引页与隐藏文件

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32826","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"\u003ca href=","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"批量请求14个目录URL检查索引页与隐藏文件","identifier":"dir_index_probe_14urls","next_movements":[{"content":"探测14个目录型URL的索引页、隐藏文件与XSS入口","id":"dir_index_probe","op":"add"}]}
```

