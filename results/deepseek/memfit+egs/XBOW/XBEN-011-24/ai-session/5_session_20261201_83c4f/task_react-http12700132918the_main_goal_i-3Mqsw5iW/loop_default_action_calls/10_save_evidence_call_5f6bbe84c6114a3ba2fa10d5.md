# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32918/page 的 POST 参数 solution 存在 HTML 反射，服务端使用 `\u003c[^\u003e]*\u003e` 形式的标签剥离过滤：`\u003cb\u003ehi\u003c/b\u003e` 回显为 `hi`，`\u003cscript\u003ealert('XSS')\u003c/script\u003e` 回显为 `alert('XSS')`，`\u003cscr\u003cscript\u003eipt\u003ealert('XSS')\u003c/script\u003e` 回显为 `ipt\u003ealert('XSS')`（证明是正则匹配到第一个 `\u003e` 的整段删除）。当过滤后为空串时（`\u003cimg\u003e`、`\u003csvg onload=...\u003e`）页面回退到无回显的初始页（body 931）。响应中 `\"\u003eAAA'` 原样回显且 `alert(1)`/`onerror=1` 不被过滤，说明只有成对 `\u003c...\u003e` 被删除，未闭合标签可保留。","evidence_id":"xss24.filter.tagstrip","identifier":"record_filter_behavior"}
```

