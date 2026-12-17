# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 返回状态码与长度差异；全 404 则记录否定结论收口","directly_call_identifier":"hidden_path_probe_round2","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32873","concurrent":3,"https":"auto","max-body-size":2048,"method":"GET","redirect-times":3,"regexp-match":"[Ff][Ll][Aa][Gg]\\{[^}]*\\}|[Ss]ecret","timeout":10}}
```

