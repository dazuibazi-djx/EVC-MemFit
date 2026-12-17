# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"p2-baseline","outcome":"resolved","reason":"已发送基线 name=xsstest（body 923，回显 xsstest）与探针 name=xsstest\u003c\u003e\"'\u0026（body 928，+5 字节即 5 个特殊字符原样），逐字符差异确认无 HTML 转义。","refs":["item_id:605","item_id:610"]},{"id":"p2-context","outcome":"resolved","reason":"上下文与机制已判定：反射点为 HTML 正文（form 内 input 之后），非属性/script/URL/JSON；响应无 CSP；过滤为字符删除型（/ 删除，\u003c\u003e\"'\u0026() 保留），含 \u003cscript\u003e...\u003c/script\u003e 或 \u003cimg\u003e 整段丢弃（item_id:623、item_id:628）；页面无 JS、无存储写入，判定为反射型。","refs":["item_id:623","item_id:628","reflection_diff"]}],"current":"p2-evidence"}}
```

