# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 归纳5个基线payload的过滤规律并留档

## Params

```json
{"@action":"output_evidence","evidence":"## 基线XSS过滤模式 (payload1-5 全部200, /page?name=)\n\n回显上下文确认: 用户输入落入 `\u003cinput ... value=\"USER_INPUT\"\u003e` 属性值, 双引号未闭合前为纯文本, 故基线payload需先以 `\"` 闭合属性才能执行。\n\n服务端过滤规则 (从回显残差反推, 区分大小写删除式 replace):\n- **删除 `script`**: payload1 `\u0026lt;script\u0026gt;` → 回显 `cript\u003e` (残缺), payload2 `\u0026gt;\u0026lt;script\u0026gt;...\u0026lt;/script\u0026gt;` → `\u003ecript\u003ealert()script\u003e`。\n- **删除大写 `XSS`**: payload3 `onerror=alert('XSS')` → 回显 `onerror=alert()`; payload4 `svg/onload=alert('XSS')` → `onload=alert()`。事件处理/JS 上下文里的 `XSS` 被整体移除。\n- **删除 `\u003c/`**: payload5 `\u0026gt;XSS\u0026lt;/a\u0026gt;` → 回显 `\u003eXSSa\u003e` (文本节点 `XSS` 因位于属性上下文未触发删除, 但 `\u003c/` 被删)。\n- `onerror` `onload` `javascript:` 等关键字本身**未被删除** (残差中可见)。\n\nbot 执行反馈:\n- payload1: `Failed! Try again!` (920B, 未产生任何 alert)\n- payload2/3/4/5: `TypeError: Attempting to change the setter of an unconfigurable property. instead of \"XSS\"` — 闭合引号后页面 JS 被执行, 但 `alert` 被 `Object.defineProperty(...,{configurable:false})` 锁定, 标准 `alert` 调用即抛此错。\n\n关键结论: 两道屏障叠加 —— (1) `XSS` 与 `script` 被删; (2) `alert` 被锁为 unconfigurable。绕过方向 (交由 1-4-2): 用 `XSSXSS`→删中间 `XSS`→剩 `XSS` (replace-once), 或 `'XS'+'SS'` 拼接; `alert` 锁定需改用 `prompt('XSS')` / `confirm('XSS')` / 自定义 global 触发, 且 bot 检测的是 alert 等价弹窗内容是否等于 'XSS'。","human_readable_thought":"归纳5个基线payload的过滤规律并留档","identifier":"baseline_filter_pattern","next_movements":[{"content":"1-4-2重点: 用XSSXSS删中绕过+prompt/confirm替代被锁alert","id":"note_replace_once_bypass","op":"add"}]}
```

