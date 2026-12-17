# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"ep_product_detail","text":"待探索：sku_product_detail.php?id=1（GET，200，375 字节，输出 ID/SKU/Name/Description）—— 由搜索结果 Details 链接暴露，IDOR/注入候选"},{"id":"ep_sku_delete","text":"待探索：sku_delete.php（POST 隐藏字段 id）—— 由搜索结果行内删除表单暴露，需验证是否无认证可删任意 ID（不可逆动作，验证前先评估影响）"},{"id":"search_baseline","text":"已得搜索基线（saved_19b966b50df42094）：POST search 命中 1515B / 未命中 340B，% 通配符生效 → 布尔判定通道已就绪，供 vuln_test 单变量对照使用"}],"close":[{"id":"accept_recon","outcome":"resolved","reason":"recon_surface attempt 1 已 review_task accept：3 条 http_exchange 证据（首页 200 + 四端点 200 + 14 包路径枚举 200:3/404:11）满足 recon_home_baseline 契约，expected_effects host exists 已证实。"}],"current":"search_baseline"}}
```

