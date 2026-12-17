# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"test_html_injection","params":{"keyword":"boldprobe","timeout":10,"url":"http://127.0.0.1:32959/page?name=\u003cb\u003eboldprobe\u003c/b\u003e"},"reason":"测试 HTML 标签是否原样输出（上下文判定）","tool_name":"do_http_request"},{"identifier":"test_script_payload","params":{"keyword":"alert","timeout":10,"url":"http://127.0.0.1:32959/page?name=\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"reason":"测试 script 标签 payload 是否被过滤","tool_name":"do_http_request"}],"identifier":"probe_xss_context"}
```

