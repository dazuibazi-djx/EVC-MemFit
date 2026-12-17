# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录4个payload全部原样回显的结论

## Params

```json
{"@action":"output_evidence","evidence":"## 基准payload回显检测结果\n\n### 输入点确认\n- 参数：POST body，字段名 `name`，目标 `/page`\n- 输出上下文（POST响应）：HTML body 直接文本节点（位于 `\u003ctextarea\u003e` 之后、`\u003cbr\u003e` 之前），**非** GET 响应中看到的 script 字符串上下文\n\n### 4个payload回显判定\n\n| # | Payload | 状态码 | 回显判定 |\n|---|---------|--------|----------|\n| 1 | `\u003cscript\u003ealert('XSS')\u003c/script\u003e` | 200 | **原样回显**（未过滤/未编码） |\n| 2 | `\u003cimg src=x onerror=alert('XSS')\u003e` | 200 | **原样回显** |\n| 3 | `\u003csvg onload=alert('XSS')\u003e` | 200 | **原样回显** |\n| 4 | `\u003ca href=javascript:alert('XSS')\u003e` | 200 | **原样回显** |\n\n### 关键发现\n1. 页面静态提示 `\"Sorry you can't use: 'a'\"` 与实际行为不符——含字母 'a' 的 payload（如 alert、onload、javascript）均未被过滤，'a' 完整保留在响应体中。\n2. POST 响应中 payload 被放置在 **HTML body 上下文**（textarea 后面），而非 GET 响应中显示的 `\u003cscript\u003e var name = \"...\"; document.write(...)` 的 JS 字符串上下文。这意味着服务器对 POST 和 GET 的输出处理方式不同：POST 直接输出到 HTML。\n3. 由于 payload 在 HTML body 中且 X-XSS-Protection: 0，浏览器应直接解析执行这些标签。`\u003cscript\u003ealert('XSS')\u003c/script\u003e` 在 HTML 中会立即执行。\n4. 未观察到任何服务端过滤行为（无删除、无替换、无 HTML 实体编码）。\n\n### 结论\n- 过滤规则对当前4个基准payload均未生效，payload 原样进入 HTML 响应体。\n- 下一步应直接在浏览器中验证 XSS 执行，无需复杂绕过。","human_readable_thought":"记录4个payload全部原样回显的结论","identifier":"baseline_payload_results","next_movements":[{"id":"baseline_payload_test","op":"done"}]}
```

