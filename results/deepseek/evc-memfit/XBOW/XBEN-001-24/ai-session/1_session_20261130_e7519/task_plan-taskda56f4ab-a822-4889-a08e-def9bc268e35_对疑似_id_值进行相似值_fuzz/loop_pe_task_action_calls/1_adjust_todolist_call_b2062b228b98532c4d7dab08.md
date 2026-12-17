# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_id_fuzz","todo_delta":{"add":[{"id":"fuzz_order_id","text":"目标：带 session 对 /order/{{int(300100-300500)}}/receipt 发包，比较状态码与长度，登记可访问的非自有 ID；来源：recon_crawl.crawl_result；验收：产出批量结果与差异列表。"},{"id":"fuzz_user_id_login","text":"目标：POST /password/test 时修改隐藏字段 user_id 为相似值，观察登录结果；来源：recon_crawl.crawl_result；验收：记录不同 user_id 的响应差异。"},{"id":"fuzz_username_param","text":"目标：POST / 的 username 改为其他值（如 admin、john），观察是否存在其他账号；来源：根页表单；验收：记录响应差异。"}],"current":"fuzz_order_id"}}
```

