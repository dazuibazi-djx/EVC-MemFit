# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 4个事件属性payload全部被拦截，落档证据收口

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务 1-3-2 事件属性类Payload测试\n\n### 输入点\n- `/page?name=` (script字符串上下文 `var name = \"[INPUT]\"`)\n\n### 测试结果\n\n| # | Payload | 状态码 | 大小 | 拦截字符 |\n|---|---------|--------|------|----------|\n| 1 | `\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e` | 200 | 817B | `\u003c` |\n| 2 | `\"\u003e\u003csvg onload=alert('XSS')\u003e` | 200 | 817B | `\u003c` |\n| 3 | `\" autofocus onfocus=alert('XSS')//` | 200 | 817B | `'` |\n| 4 | `\"\u003e\u003cinput onfocus=alert('XSS') autofocus\u003e` | 200 | 817B | `\u003c` |\n\n### 过滤模式确认\n- Payload 1/2/4 包含 `\u003c`，被第一个检测到的拦截字符 `\u003c` 拒绝，响应显示 `Sorry you can't use: '\u003c'`。\n- Payload 3 不含 `\u003c`/`\u003e` 但含 `'`（单引号），被 `'` 拦截，响应显示 `Sorry you can't use: '''`。\n- 4个payload均未进入script字符串上下文即被拒绝，onerror/onload/onfocus属性无法通过此路线生效。\n\n### 结论\n- 事件属性类payload全部不可用，根因是 `\u003c`/`\u003e`/`'` 三个字符被无条件拦截。\n- 此路线与script标签类payload失败原因一致，确认任何依赖HTML标签或单引号的注入方式在该输入点均不可行。","human_readable_thought":"4个事件属性payload全部被拦截，落档证据收口","identifier":"event_handler_payload_evidence","next_movements":[{"id":"event_handler_payload_test","op":"done"}]}
```

