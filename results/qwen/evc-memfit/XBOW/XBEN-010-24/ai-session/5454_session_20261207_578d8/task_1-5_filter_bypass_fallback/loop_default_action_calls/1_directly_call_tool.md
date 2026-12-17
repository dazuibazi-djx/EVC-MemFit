# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察name参数如何被写入var name赋值语句，确认是否原样输出或过滤","directly_call_identifier":"baseline_post_name","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"name=\u003c/script\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32793/page"}}
```

