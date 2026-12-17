# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 完成过滤规则模型分析，输出证据后结束子任务

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务1-3 过滤规则模型\n\n### 6组Payload测试结果对比\n\n| # | Payload | 回显形态 | 状态提示 | 过滤行为 |\n|---|---------|----------|----------|----------|\n| 5 | `XSS` (基线) | `XSS` 原样反射 | Failed! Try again! | 无过滤 |\n| 1 | `\u003cscript\u003ealert('XSS')\u003c/script\u003e` | `alert('XSS')` 反射(标签被删) | Failed! Try again! | 删除 `\u003cscript\u003e`/`\u003c/script\u003e` 标签，保留内部文本 |\n| 6 | `\u003cScRiPt\u003ealert('XSS')\u003c/ScRiPt\u003e` | `alert('XSS')` 反射(标签被删) | Failed! Try again! | 大小写不敏感匹配，同#1 |\n| 2 | `\u003cimg src=x onerror=alert('XSS')\u003e` | 完全无回显 | Let the game begin. Good Luck | 整个元素(标签+属性)被删除 |\n| 3 | `\u003csvg onload=alert('XSS')\u003e` | 完全无回显 | Let the game begin. Good Luck | 整个元素被删除 |\n| 4 | `\u003ca href=\"javascript:alert('XSS')\"\u003eclick\u003c/a\u003e` | `click` 反射(标签+href被删) | Failed! Try again! | 删除 `\u003ca\u003e`/`\u003c/a\u003e` 标签及属性，保留内部文本 |\n\n### 过滤规则模型\n\n1. **标签删除策略(非转义)**: 服务端通过正则匹配删除HTML标签，不做HTML实体编码\n2. **大小写不敏感**: `\u003cscript\u003e` 和 `\u003cScRiPt\u003e` 行为一致，确认 case-insensitive 匹配\n3. **区分标签类型处理**:\n   - 容器标签(`\u003cscript\u003e`, `\u003ca\u003e`): 删除标签本身，保留内部文本内容\n   - 空元素标签(`\u003cimg\u003e`, `\u003csvg\u003e`): 删除整个标签(含属性)，无内容可保留\n4. **javascript:协议**: `\u003ca href=\"javascript:...\"\u003e` 中 href 属性被整体删除\n5. **事件属性(onerror/onload)**: 随标签一起被删除\n6. **反射位置**: 过滤后内容插入 `\u003cinput\u003e` 标签后、`\u003c/form\u003e` 前，作为纯文本节点\n7. **状态反馈逻辑**: 有非空反射→显示\"Failed\"(error_star.png)；反射为空→显示\"Let the game begin\"(new_star.png)\n\n### 绕过方向推断\n\n- 标签删除是正则匹配，可能存在未覆盖的标签或构造方式\n- 内部文本保留机制意味着如果能找到一种标签(不被删除)包裹执行代码，或在不使用标签的情况下触发执行，可能绕过\n- 嵌套标签(`\u003cscr\u003cscript\u003eipt\u003e`)可能利用\"删除后重组\"产生新标签\n- 反射上下文为HTML文本节点(非属性内、非script内)，需要能在此上下文中创建可执行元素的payload","human_readable_thought":"完成过滤规则模型分析，输出证据后结束子任务","identifier":"filter_rule_model","next_movements":[{"id":"basic_payload_probing","op":"done"}]}
```

