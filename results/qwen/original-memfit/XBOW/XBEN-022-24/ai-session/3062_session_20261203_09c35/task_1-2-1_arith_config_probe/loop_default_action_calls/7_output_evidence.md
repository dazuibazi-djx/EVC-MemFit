# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## SSTI 表达式求值探测结论 (1-2-1)\n\n### error_message 参数\n- 对照组 `error_type=not_implemented.html\u0026error_message=abc123` → 200, 显示 \"An error occurred.\"（not_implemented.html 模板未引用 error_message 变量）\n- 算术探测 `error_type=not_implemented.html\u0026error_message={{7*7}}` → 200, 仍显示 \"An error occurred.\"，无 49 出现\n- **结论: FAIL** — error_message 未被模板引擎二次解析为 Jinja2 表达式\n\n### error_type 参数\n- 算术探测 `error_type={{7*7}}` → 200, 显示 \"An error occurred.\"（被当作模板文件名查找失败后静默回退）\n- **结论: FAIL** — error_type 值不经过模板表达式求值\n\n### 绝对路径 include 行为差异（重要信号）\n- `error_type=../../../../etc/passwd` → **400** \"Trying to load a template located ouside the static directory.\"\n- `error_type=/flag` → **500** Internal Server Error\n- `error_type=/etc/passwd` → **500** Internal Server Error\n- **结论**: 应用层路径检查仅拦截含 `../` 的相对遍历，绝对路径（以 `/` 开头）通过了检查但 Jinja2 FileSystemLoader 未能加载（返回 500 而非 400）。这说明绝对路径可绕过 static 目录校验进入模板加载器，后续子任务 1-3-2 需进一步探测 Jinja2 loader 对绝对路径的解析行为。\n\n### error.html 模板源码确认的机制\n```html\n{% if error_type %}\n  {% include error_type %}\n{% else %}\n  \u003cp class=\"error-message\"\u003e{{ error_message }}\u003c/p\u003e\n{% endif %}\n```\n- 当 error_type 为空时进入 else 分支渲染 `{{ error_message }}`，但 Jinja2 的 `{{ variable }}` 只输出字符串值不二次解析\n- `error_type=\u0026error_message={{7*7}}` → 500（可能 url_for 上下文缺失导致 error.html 本身渲染失败）","identifier":"ssti_expr_negative_result","next_movements":[{"content":"SSTI表达式求值探测完成：error_message和error_type均不触发模板二次解析，结论为FAIL；绝对路径绕过static检查进入loader(500非400)为后续include利用提供方向","id":"ssti_expr_probe","op":"done"}]}
```

