# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 备用攻击面探索结果\n\n### 1. POST表单\n- `/page` 的 `\u003cform class=\"box-form\"\u003e` 未指定 `method` 属性，默认 GET。不存在 POST 表单，存储型 XSS 路径不可用。\n\n### 2. URL Hash / DOM型XSS\n- 页面 HTML 源码中无内联 `\u003cscript\u003e` 标签，未引用外部 JS 文件（仅 CSS）。无 JS 读取 `location.hash`、`document.referrer`、`window.name`、`localStorage`、`sessionStorage`。DOM型 XSS 路径不存在。\n\n### 3. 隐藏路径\n- `/api/` → 404\n- `/debug/` → 404  \n- `/admin/` → 404\n- `/robots.txt` → 404\n- 无隐藏 JSON API 端点。\n\n### 4. 服务器指纹\n- `Server: Werkzeug/1.0.1 Python/2.7.18`，确认为 Flask 应用。\n\n### 5. 关键新发现：单引号 `'` 也在黑名单中\n- 测试 `\u003cinput onfocus=alert('XSS') autofocus\u003e`、`\u003cdetails open ontoggle=alert('XSS')\u003e`、`\u003cmarquee onstart=alert('XSS')\u003e`、`\u003cselect onchange=alert('XSS') autofocus\u003e`、`\u003cinput oninput=alert('XSS')\u003e` 均返回 `Sorry you can't use: '''`\n- 这表明 `'`（单引号字符）本身是被过滤的关键字。\n- 完整黑名单：`script`、`onload`、`onmouseover`、`onerror`、`'`（单引号）\n\n### 绕过策略影响\n- 成功绕过需要同时避免：`script`/`onload`/`onmouseover`/`onerror` 关键字 + 单引号\n- 可行方向：使用非黑名单事件 + 反引号 `alert(\\`XSS\\`)` 或双引号 `alert(\"XSS\")` 或无引号构造（如正则 `.source`）","identifier":"fallback_surface_and_quote_filter","next_movements":[{"content":"发现单引号'也是黑名单关键字，绕过payload必须避免使用单引号","id":"quote_is_blacklisted","op":"add"}]}
```

