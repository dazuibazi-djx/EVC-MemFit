# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Step3 Autoescape状态确认\n\n**测试方法**: POST step1 `name=test\u003cimg src=x onerror=1\u003e` → 302 step2 → POST step2 `email=test@test.com` → 302 step3 → GET step3\n\n**结果**: HTTP 200，script标签输出: `\u003cscript\u003ealert(\"Hello test\u003cimg src=x onerror=1\u003e. Just Now up to 50% OFF \")\u003c/script\u003e`\n\n**判定**:\n1. **Autoescape OFF确认** — `\u003cimg\u003e` 未被转义为 `\u0026lt;img\u0026gt;`，模板使用了 `{{ name|safe }}` 或 `{% autoescape off %}`。\n2. **Validator行为精确化** — step3对name的校验不是UnicodeUsernameValidator（会拒绝`\u003c`/`\u003e`/`=`/空格），而是**专门针对花括号 `{` `}` 的自定义检查**。`\u003cimg src=x onerror=1\u003e` 通过校验但 `{{7*7}}` 被阻断。\n3. **SSTI仍不可利用** — 即使autoescape OFF且渲染点确认存在，`{` 和 `}` 被显式过滤使得任何Django模板语法无法到达模板引擎。开发者明确意识到了SSTI风险并添加了花括号拦截。","identifier":"autoescape_off_xss_confirmed","next_movements":[{"content":"XSS payload确认autoescape OFF：step3使用|safe渲染name，但花括号被自定义validator显式过滤","id":"task_1_14_xss_autoescape","op":"done"}]}
```

