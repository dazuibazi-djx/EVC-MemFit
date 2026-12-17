# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-8","outcome":"dismissed","reason":"sku_delete id 注入变体（OR 1=1、union、引号）无差异（记录未被动删除），属 prepared 参数；写操作本身匿名可用，但为正常功能，无权限模型证据"},{"id":"todo-2","outcome":"resolved","reason":"已系统测试 search/detail/add/delete 的 SQLi/SSTI（均无区分性证据）与 sku_url SSRF（已确认并上报风险）；内部 API skumodel:4455 全部已知路径（/,/sku_transfer,/sku_validation,/sku_process,flag/article 等十余个变体）均无 flag 端点，POST 通道被端口校验阻断，flag 无法通过现有入口提取"}],"current":null}}
```

