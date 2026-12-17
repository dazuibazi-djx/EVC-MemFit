# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 确认name参数回显上下文及服务端JS执行行为

## Params

```json
{"@action":"output_evidence","evidence":"## 1-1-2 输入点识别结论\n\n**注入点**: GET /page?name=\u003cpayload\u003e\n\n**HTML回显上下文**: 用户输入被插入到 `\u003cinput type=text name=name placeholder=\"Enter your name...\" \u003e` 之后，格式为 `\u003e ${value}\u003e`，即文本节点上下文，位于input标签闭合`\u003e`之后、一个额外`\u003e`之前。\n\n**服务端JS执行确认**: 响应中出现 `Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of \"XSS\"` — 说明服务端会渲染/执行回显的HTML中的JavaScript，并检测是否调用了 `alert(\"XSS\")`。\n\n**过滤线索**: 当发送 `UNIQUE_MARKER_12345`（非JS payload）时，服务端尝试执行它并抛出TypeError，表明服务端对name参数内容进行eval或类似JS执行操作。xss31关卡要求payload执行后调用 `alert(\"XSS\")` 获取成功响应。","human_readable_thought":"确认name参数回显上下文及服务端JS执行行为","identifier":"identify_name_param_injection","next_movements":[{"id":"challenge_page_analysis","op":"done"}]}
```

