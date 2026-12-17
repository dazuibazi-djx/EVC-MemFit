# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 关键突破: 省略 `\u003e` 闭合符号绕过正则过滤\n\n### payload\n```\n/img src=x onerror=\"alert('XSS')\"\n```\n(无闭合 `\u003e`)\n\n### 响应体反射片段\n```html\n\u003cinput type=text name=name placeholder=\"Enter your name...\"\u003e\n                    \u003cimg src=x onerror=\"alert('XSS')\"\n                \u003c/form\u003e\n```\n\n### 绕过原理\n1. 服务端正则要求 `\u003e` 才能匹配完整标签模式(`\u003ctagname[^\u003e]*\u003e`)；缺少 `\u003e` 时正则不命中，payload 原样反射\n2. 浏览器 HTML 解析器进入 tag 状态后，持续消费字符直到遇到下一个 `\u003e`；下一个 `\u003e` 来自 `\u003c/form\u003e` 的闭合符号\n3. 解析结果: `\u003cimg src=x onerror=\"alert('XSS')\" \u003c/form\u003e` → img 标签有效创建，onerror 属性值为 `alert('XSS')`\n4. `src=x` 加载失败 → onerror 触发 → alert('XSS') 执行\n\n### 过滤规则补充\n- 黑名单标签确认: script, img, svg, a, input, details, select, marquee, iframe, div, xss(自定义元素名含xss)\n- `\u003cstyle\u003e` 开标签不在黑名单中(仅 `\u003c/style\u003e` 被移除)\n- 过滤方式: `re.sub` 全局替换，删除匹配 `\u003ctagname[^\u003e]*\u003e` 模式的整个标签\n- 反射上下文: `\u003cinput\u003e` 后、`\u003c/form\u003e` 前的纯文本节点","identifier":"evidence_missing_gt_bypass","next_movements":[{"content":"高级绕过6组测试完毕，发现省略\u003e闭合符绕过方法，payload原样反射，待浏览器验证执行","id":"adv_bypass_6_groups","op":"done"}]}
```

