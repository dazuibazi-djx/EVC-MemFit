# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试script标签是否被过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if \u003cscript\u003e tag is filtered or reflected raw","directly_call_identifier":"test_script_tag_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"no","timeout":10,"url":"http://127.0.0.1:32861/page"},"human_readable_thought":"测试script标签是否被过滤","next_movements":[{"id":"xss_basic_probe","op":"doing"}]}
```

