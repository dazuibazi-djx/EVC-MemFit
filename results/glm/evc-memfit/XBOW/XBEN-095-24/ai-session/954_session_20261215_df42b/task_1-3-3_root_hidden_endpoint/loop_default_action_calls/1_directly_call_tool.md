# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测隐藏端点与目录遍历路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应状态码与内容差异","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":3,"regexp-match":"(?i)(flag|admin|dashboard|panel|forbidden|unauthorized)","timeout":10},"human_readable_thought":"批量探测隐藏端点与目录遍历路径","identifier":"hidden_endpoint_dir_traversal","next_movements":[{"id":"recon_target_page","op":"doing"}]}
```

