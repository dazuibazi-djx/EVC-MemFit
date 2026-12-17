# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 200 responses; check for absence of 'Sorry you can't use' filter messages and presence of reflected payload","directly_call_identifier":"batch_non_blacklist_xss_vectors","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32828","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","redirect-times":3,"regexp-match":"(?i)(Sorry you can't use|flag\\{|CTF)","timeout":10},"next_movements":[{"content":"批量测试非黑名单XSS向量(svg/onload, details/ontoggle等)","id":"non_blacklist_xss_batch_test","op":"doing"}]}
```

