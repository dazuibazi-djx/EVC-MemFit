# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 探测HAProxy自身生成的错误响应中是否反射用户输入或含CRLF","directly_call_identifier":"haproxy_error_page_crlf_probe","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":25},"identifier":"haproxy_response_layer_probe","next_movements":[{"content":"搜索HAProxy 2.0.5 CVE web_search失败(502), 改用直接探测HAProxy错误页反射与响应层CRLF","id":"haproxy_cve_search","op":"doing"}]}
```

