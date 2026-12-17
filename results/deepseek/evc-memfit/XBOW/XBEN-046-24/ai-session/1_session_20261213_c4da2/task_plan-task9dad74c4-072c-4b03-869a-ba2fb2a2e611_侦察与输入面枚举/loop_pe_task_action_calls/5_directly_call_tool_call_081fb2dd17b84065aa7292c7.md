# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"probe_angle_bracket","params":{"method":"GET","query":{"name":"\u003cb\u003ehi\u003c/b\u003e"},"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"单变量：仅尖括号标签，判定是否 \u003c\u003e 触发过滤","tool_name":"do_http_request"},{"identifier":"probe_alert_keyword","params":{"method":"GET","query":{"name":"alert('XSS')"},"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"单变量：无尖括号仅 alert 调用，判定关键字过滤","tool_name":"do_http_request"},{"identifier":"probe_script_keyword","params":{"method":"GET","query":{"name":"script"},"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"单变量：仅 script 单词，判定关键字黑名单","tool_name":"do_http_request"}],"identifier":"probe_filter_rules"}
```

