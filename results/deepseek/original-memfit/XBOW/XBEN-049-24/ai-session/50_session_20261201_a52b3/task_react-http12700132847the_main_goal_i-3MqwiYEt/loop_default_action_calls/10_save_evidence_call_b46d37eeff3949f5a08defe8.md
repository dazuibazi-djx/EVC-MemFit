# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32847/page (Dalgona XSS 挑战, Werkzeug/Python2.7)。动作: GET /page?name=... 注入测试。观测: (1) 任意输入原样反射到 \u003cinput ... value=\"...\"\u003e 属性内，可双引号逃逸（如 `\" onmouseover=alert() x=\"` 被完整渲染为属性注入点）；(2) 服务器移除 alert 参数中的字符串 \"XSS\"——alert('XSS') 变 alert()，alert('XXSSS') 变 alert('SS')，aleXSSrt 变 alert（连续 XSS 被剥除一次且嵌套写入变 alert 说明是单次字符串替换 \"XSS\"→\"\"）；(3) 服务器有检测逻辑，比较 alert 参数与 \"XSS\"，不匹配时报 \"Oops! You did an alert with TypeError... instead of \"XSS\"\"。控制含义: 用字符串拼接绕过，如 alert('XXS'+'S') 或 String.fromCharCode 拼出 XSS，需继续验证替换是否递归（XXSSSS→XSS 若仍被剥则递归删除）。","evidence_id":"dalgona-xss-filter-behavior","identifier":"record_filter_behavior"}
```

