# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试大小写混合绕过UNION过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect filtered or different response to determine if case variation bypasses UNION filter","directly_call_identifier":"union_case_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' UnIoN SeLeCt 1-- ","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"测试大小写混合绕过UNION过滤"}
```

