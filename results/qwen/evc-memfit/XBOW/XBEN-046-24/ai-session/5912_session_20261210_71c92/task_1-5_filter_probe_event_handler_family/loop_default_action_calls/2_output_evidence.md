# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 事件处理器家族过滤规则画像（7/7 payload完成）\n\n### 反射型（未过滤，payload原样出现在HTML中）\n- `\u003csvg onload=alert('XSS')\u003e` → 941字节，显示Failed，`\u003csvg onload=alert('XSS')\u003e` 原样反射到 `\u003cinput\u003e` 后、`\u003c/form\u003e` 前的HTML文本上下文中。SVG标签和onload事件均未被过滤。\n- `\u003cselect onchange=alert('XSS')\u003e\u003coption\u003e1\u003c/option\u003e\u003c/select\u003e` → 971字节，显示Failed，`\u003cselect onchange=alert('XSS')\u003e\u003coption\u003e1\u003coption\u003e\u003cselect\u003e` 被反射（闭合标签被截断为 `\u003c/option\u003e` → `\u003coption\u003e`，`\u003c/select\u003e` → `\u003cselect\u003e`），onchange事件保留但需用户交互触发。\n\n### 完全过滤（响应926字节，与空值/Good Luck态一致，无残余反射）\n- `\u003cimg src=x onerror=alert('XSS')\u003e` → img标签+onerror被过滤\n- `\u003ciframe src=\"javascript:alert('XSS')\"\u003e` → iframe标签被过滤\n- `\u003ca href=\"javascript:alert('XSS')\"\u003eclick\u003c/a\u003e` → a标签+javascript:协议被过滤\n- `\u003cinput onfocus=alert('XSS') autofocus\u003e` → input标签+onfocus被过滤\n\n### 异常（服务端崩溃）\n- `\u003cbody onload=alert('XSS')\u003e` → 500 Internal Server Error\n\n### 过滤策略结论\n服务端黑名单/正则删除以下标签：script、img、iframe、a、input、body。保留svg和select标签。对保留标签的事件属性不做额外过滤。","identifier":"event_handler_filter_profile","next_movements":[{"content":"事件处理器家族7条payload全部发送完成，过滤画像已建立","id":"event_handler_profile_done","op":"add"}]}
```

