# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 观察各变体响应长度差异（1515B=查询空/5630B=被过滤/其他长度=命中 secret 帖子）；无差异则换 SQLi/编码变体","directly_call_identifier":"category_param_tamper_round1","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32873","concurrent":3,"https":"auto","max-body-size":4096,"method":"GET","regexp-match":"[Ff][Ll][Aa][Gg]\\{[^}]*\\}|[Ss]ecret|flag","timeout":10}}
```

