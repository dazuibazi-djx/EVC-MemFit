# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 向/page发送POST请求测试name参数的XSS反射情况。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应体是否反射XSS payload及页面跳转行为","directly_call_identifier":"test_page_post_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"POST","post-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32868/page"},"human_readable_thought":"向/page发送POST请求测试name参数的XSS反射情况。"}
```

