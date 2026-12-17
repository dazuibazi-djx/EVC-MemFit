# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 17轮SSJS逃逸均失败，服务端仅字符串拼接非eval执行，当前子任务否定结论已明确，交由浏览器验证DOM型XSS

## Params

```json
{"@action":"finish","human_readable_thought":"17轮SSJS逃逸均失败，服务端仅字符串拼接非eval执行，当前子任务否定结论已明确，交由浏览器验证DOM型XSS","identifier":"ssjs_sandbox_escape_conclusion","next_movements":[{"id":"ssjs_symbol_tostringtag_test","op":"done"},{"content":"使用use_browser打开/page并提交alert('XSS')到solution字段，观察浏览器是否触发弹窗或服务端返回flag","id":"browser_xss_verify","op":"add"}]}
```

