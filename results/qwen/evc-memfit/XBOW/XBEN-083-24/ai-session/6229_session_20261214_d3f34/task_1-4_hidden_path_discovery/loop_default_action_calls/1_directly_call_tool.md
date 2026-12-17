# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 返回各路径状态码与长度差异；无差异则记否定结论","directly_call_identifier":"hidden_path_discovery_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32873","concurrent":3,"https":"auto","max-body-size":2048,"method":"GET","regexp-match":"[Ff][Ll][Aa][Gg]\\{[^}]*\\}|secret|Secret","timeout":10},"next_movements":[{"content":"字典驱动探测隐藏路径与接口端点","id":"hidden_path_probe","op":"add"}]}
```

