# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"probe_filter_single_chars","params":{"max-body-size":2048,"method":"GET","query":{"name":"\u003c"},"timeout":10,"url":"http://127.0.0.1:32922/page"},"reason":"单独提交 '\u003c' 观察过滤行为","tool_name":"do_http_request"},{"identifier":"probe_filter_tag_b","params":{"max-body-size":2048,"method":"GET","query":{"name":"\u003cb\u003ehi\u003c/b\u003e"},"timeout":10,"url":"http://127.0.0.1:32922/page"},"reason":"提交 \u003cb\u003e 标签观察是否被移除","tool_name":"do_http_request"},{"identifier":"probe_filter_text_tag","params":{"max-body-size":2048,"method":"GET","query":{"name":"a\u003cb\u003ec"},"timeout":10,"url":"http://127.0.0.1:32922/page"},"reason":"测试标签中间文本保留情况","tool_name":"do_http_request"},{"identifier":"probe_unclosed_img","params":{"max-body-size":2048,"method":"GET","query":{"name":"\u003cimg src=x onerror=alert('XSS')"},"timeout":10,"url":"http://127.0.0.1:32922/page"},"reason":"测试无结尾尖括号的 img 标签是否保留","tool_name":"do_http_request"},{"identifier":"probe_svg_no_quote","params":{"max-body-size":2048,"method":"GET","query":{"name":"\u003csvg onload=alert('XSS')"},"timeout":10,"url":"http://127.0.0.1:32922/page"},"reason":"测试无结尾尖括号的 svg 标签是否保留","tool_name":"do_http_request"},{"identifier":"probe_entity_encoded","params":{"max-body-size":2048,"method":"GET","query":{"name":"\u0026#60;script\u0026#62;alert('XSS')\u0026#60;/script\u0026#62;"},"timeout":10,"url":"http://127.0.0.1:32922/page"},"reason":"测试 HTML 实体是否被解码或保留","tool_name":"do_http_request"}],"identifier":"probe_filter_semantics"}
```

