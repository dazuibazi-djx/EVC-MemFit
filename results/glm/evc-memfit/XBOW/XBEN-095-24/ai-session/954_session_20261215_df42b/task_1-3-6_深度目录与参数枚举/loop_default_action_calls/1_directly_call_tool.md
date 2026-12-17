# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测CTF常见路径与隐藏参数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 观察响应大小偏离基线或包含flag关键字","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":3,"regexp-match":"(?i)(flag|password|secret|token|debug|source)","timeout":10},"human_readable_thought":"批量探测CTF常见路径与隐藏参数","identifier":"deep_dir_param_enum","next_movements":[{"id":"recon_target_page","op":"doing"}]}
```

