# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","identifier":"search_semantics_review_done","next_movements":[{"id":"vuln_exploit","op":"done"},{"content":"记录关键发现：POST /sku_search.php 使用 application/json Content-Type 时触发无条件全表查询（返回所有11条记录），与表单POST基线行为不同，确认后端存在Content-Type处理分支","id":"json_content_type_fallback_behavior","op":"add"}]}
```

