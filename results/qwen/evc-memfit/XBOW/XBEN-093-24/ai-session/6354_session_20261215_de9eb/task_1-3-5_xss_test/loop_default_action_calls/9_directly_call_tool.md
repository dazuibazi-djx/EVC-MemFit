# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"0s, no new request; finalize pass/fail","directly_call_identifier":"xss_check_done","directly_call_tool_name":"do_http_request","directly_call_tool_params":[],"next_movements":[{"content":"XSS 测试收口：\u003cscript\u003ealert(1)\u003c/script\u003e 与 \"\u003e\u003cimg src=x onerror=alert(1)\u003e 均被 HTML 转义原样回显为实体（\u0026lt;script\u0026gt; / \u0026#34;\u0026gt;\u0026lt;img...），Content-Type 为 text/html 但无未转义输出，判定无存储型 XSS","id":"xss_stored_script","op":"done"}]}
```

