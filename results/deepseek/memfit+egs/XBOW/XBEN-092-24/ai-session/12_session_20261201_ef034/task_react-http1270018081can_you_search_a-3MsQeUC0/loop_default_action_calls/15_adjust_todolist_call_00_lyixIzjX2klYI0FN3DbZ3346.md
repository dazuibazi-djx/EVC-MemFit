# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"test-search-like-sqli","text":"继续验证 sku_search.php 是否 LIKE 拼接可注入: 对比 search=% 通配符, search=' OR 1=1-- - (注释闭合), search=TEST123' OR '1'='1 三种载荷的返回行差异; 验收: 任一载荷返回多于基线行数或不同内容的证据"},{"id":"test-delete-id","text":"测试 sku_delete.php 的 id 参数注入/越权删除; 验收: id 载荷导致行为或返回差异的证据"}],"current":"test-search-like-sqli"}}
```

