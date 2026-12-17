# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"若普通标签保留回显，则过滤针对特定关键字","identifier":"probe_b_tag","params":{"form":{"solution":"\u003cb\u003ehi\u003c/b\u003e"},"method":"POST","timeout":25,"url":"http://127.0.0.1:32918/page"},"reason":"测试普通 HTML 标签是否被回显或遭拦截","tool_name":"do_http_request"},{"expectations":"判断 img 关键宇是否触发重置","identifier":"probe_img_tag_only","params":{"form":{"solution":"\u003cimg\u003e"},"method":"POST","timeout":25,"url":"http://127.0.0.1:32918/page"},"reason":"只测试 img 标签体（无事件）","tool_name":"do_http_request"},{"expectations":"判断 onerror 关键宇是否触发重置","identifier":"probe_onerror_only","params":{"form":{"solution":"onerror=1"},"method":"POST","timeout":25,"url":"http://127.0.0.1:32918/page"},"reason":"只测试 onerror 关键字（无标签）","tool_name":"do_http_request"},{"expectations":"判断 alert 关键宇是否被过滤","identifier":"probe_alert_word","params":{"form":{"solution":"alert(1)"},"method":"POST","timeout":25,"url":"http://127.0.0.1:32918/page"},"reason":"只测试 alert 关键宇的回显","tool_name":"do_http_request"}],"identifier":"probe_filter_rules"}
```

