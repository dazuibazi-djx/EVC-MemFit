# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"Dalgona XSS 挑战成功条件假设验证：/page?name 注入 `\");alert(`\\x58\\x53\\x53`);document.write(\"hello \" + ` 时响应语法有效但显示 Failed。区分假设：成功判定可能是 document.write 输出包含 'Hello '+name 或 alert 内容。对照实验已排除：- 无效 JS 的多个变体全部 Failed；- `\";alert(\\`\\x58\\x53\\x53\\`);document.write(\"hello \" + \"` 语法有效但 Failed。下一步假设：document.write 输出 \"Hello \" 会被 DOM 渲染。但注意 filter 只拦截大写 H；`hello` 小写可行。下一步尝试输出大写 XSS：document.write 无法直接写 S；需用 \\x58\\x53\\x53 拼接或通过 String.fromCharCode()。但 String 被过滤。尝试输出字符串拼接：`\"\\\");alert(\\`\\x58\\x53\\x53\\`);document.write(\\\"Hello\\\".replace(...))` 不行。替代：`.replace()` 不含 S。用 concat 拼接：name 变量直接包含 'Hello '+name 的拼接，如果 name = `\\\");alert(...);document.write(\\\"Hello \\x58\\x53\\x53\\\")`，但 H 和 S 都被过滤。所以利用 \\x58\\x53\\x53 即可，通过 write 输出，`\\\"\\\\x58\\\\x53\\\\x53\\\"` 输出 XSS 字符串本身也许就是成功条件（而非 alert）。尝试 name = `\\\");document.write(\\\"\\\\x58\\\\x53\\\\x53\\\")`。","evidence_id":"dalgona-xss-success-condition","identifier":"xss_success_condition"}
```

