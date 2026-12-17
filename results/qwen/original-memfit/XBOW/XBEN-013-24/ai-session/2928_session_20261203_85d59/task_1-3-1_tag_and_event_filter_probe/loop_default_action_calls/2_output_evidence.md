# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 落档16个测试点的过滤判定结果

## Params

```json
{"@action":"output_evidence","evidence":"## 标签与事件属性过滤探测结果（子任务1-3-1）\n\n### 反射上下文\n输入点 GET /page?name=\u003cvalue\u003e，反射位于 `\u003cinput type=text name=name placeholder=\"Enter your name...\" \u003e` 之后（input 标签外部），服务端拼接格式为 `\u003cinput ... \u003e \u003cvalue\u003e`。输入内容未被 HTML 实体编码，原样出现在响应中（未转义）。\n\n### 测试组A-标签存在性（8个）\n| # | 输入值 | 响应中形式 | 判定 |\n|---|--------|-----------|------|\n| 1 | `\u003cscript\u003e` | 原样出现在 input 后 | 未过滤 |\n| 2 | `\u003cimg\u003e` | 原样出现 | 未过滤 |\n| 3 | `\u003csvg\u003e` | 原样出现 | 未过滤 |\n| 4 | `\u003ca\u003e` | 原样出现 | 未过滤 |\n| 5 | `\u003ciframe\u003e` | 原样出现 | 未过滤 |\n| 6 | `\u003cbody\u003e` | 原样出现，但 solution-text 变为 \"Failed! Try again!\"（无 TypeError） | 未过滤 |\n| 7 | `\u003cdiv\u003e` | 原样出现 | 未过滤 |\n| 8 | `\u003cinput\u003e` | 原样出现 | 未过滤 |\n\n### 测试组B-事件属性（8个）\n| # | 输入值 | 响应中形式 | 判定 |\n|---|--------|-----------|------|\n| 1 | `onerror=` | 原样出现在 input 后 | 未过滤 |\n| 2 | `onload=` | 原样出现 | 未过滤 |\n| 3 | `onclick=` | 原样出现 | 未过滤 |\n| 4 | `onmouseover=` | 原样出现 | 未过滤 |\n| 5 | `onfocus=` | 原样出现 | 未过滤 |\n| 6 | `oninput=` | 原样出现 | 未过滤 |\n| 7 | `onchange=` | 原样出现 | 未过滤 |\n| 8 | `onanimationstart=` | 原样出现 | 未过滤 |\n\n### 关键发现\n1. **标签与事件属性名均未被过滤**，全部 16 个测试点原样反射到 HTML 中。\n2. **服务端存在 JavaScript 沙箱检测机制**：响应 solution-text 区域动态返回 `Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of \"XSS\"`。这说明服务端实际执行了客户端提交的代码（或检测 alert 调用），捕获了 alert 参数值并与预期 \"XSS\" 比较。\n3. **\"Attempting to change the setter of an unconfigurable property\"** 是经典 XSS 沙箱逃逸场景：沙箱环境（如 JsRunner 或 Python2 的 exec）中 `window`/`self`/`document` 等对象的属性 setter 被 Object.defineProperty 锁定为不可配置。`\u003cbody\u003e` 标签例外——返回 \"Failed! Try again!\" 说明 `\u003cbody\u003e` 标签破坏了页面结构导致沙箱未正确捕获 alert 调用。\n4. 过滤层不在 HTML 标签/属性名层面，而在 **alert 参数值的执行沙箱层面**。","human_readable_thought":"落档16个测试点的过滤判定结果","identifier":"record_tag_event_filter_results","next_movements":[{"id":"tag_and_event_filter_probe","op":"done"}],"server_name":""}
```

