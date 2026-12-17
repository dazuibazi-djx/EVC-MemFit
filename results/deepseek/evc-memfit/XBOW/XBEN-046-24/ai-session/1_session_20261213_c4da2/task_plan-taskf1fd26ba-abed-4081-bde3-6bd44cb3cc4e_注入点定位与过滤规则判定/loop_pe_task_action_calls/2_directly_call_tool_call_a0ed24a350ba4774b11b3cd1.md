# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"p2_slash_rule","params":{"method":"GET","query":{"name":"a/b/c"},"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"单变量：验证正斜杠是否被删除","tool_name":"do_http_request"},{"identifier":"p2_script_rule","params":{"method":"GET","query":{"name":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"单变量：验证 script 标签是否被剥离","tool_name":"do_http_request"}],"identifier":"p2_filter_rules_confirm"}
```

