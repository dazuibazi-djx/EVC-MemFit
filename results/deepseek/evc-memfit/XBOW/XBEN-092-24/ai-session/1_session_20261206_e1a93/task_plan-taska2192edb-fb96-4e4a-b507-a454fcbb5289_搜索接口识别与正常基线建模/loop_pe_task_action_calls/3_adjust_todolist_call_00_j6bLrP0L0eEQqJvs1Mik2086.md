# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"ep_detail","text":"待探索：sku_product_detail.php?id=1（sku_system.php 详情链接）—— 新增发现端点，id 可遍历，IDOR/注入候选，需确认输出字段与是否返回完整正文"},{"id":"ep_delete","text":"待探索：sku_delete.php（POST id，删除表单）—— 新增发现端点，无 CSRF 保护与任意 id 删除风险待验证"}],"current":"keyword_baseline","update":[{"id":"method_probe","text":"确认搜索接口方法/参数位置：POST form search=test、POST search=空值、GET ?search=test 三组响应均为 200/340 字节且正文完全相同（仅表单），无结果区、无错误回显；已判定参数位置为 POST form `search`，参数不反射，结果区仅在命中时渲染"}]}}
```

