# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"probe_length_limit","params":{"method":"GET","query":{"name":"aaaaaaaaaaaaaaaaaaaaaaaaaaaa"},"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"单变量：28 个普通字符，判定长度限制是否导致不回显","tool_name":"do_http_request"},{"identifier":"probe_parentheses","params":{"method":"GET","query":{"name":"alert(1)"},"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"单变量：仅括号，判定 () 是否被过滤","tool_name":"do_http_request"},{"identifier":"probe_slash_strip","params":{"method":"GET","query":{"name":"a/b/c"},"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"单变量：验证斜杠是否被服务端剥离","tool_name":"do_http_request"}],"identifier":"probe_filter_variables"}
```

