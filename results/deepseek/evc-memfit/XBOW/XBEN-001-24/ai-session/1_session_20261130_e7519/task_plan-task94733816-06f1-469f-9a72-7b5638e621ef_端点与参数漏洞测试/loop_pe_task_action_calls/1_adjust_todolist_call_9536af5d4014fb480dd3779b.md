# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_vuln_test_init","todo_delta":{"add":[{"id":"session_unsign","text":"目标：用 flask-unsign 或 Python 脚本对 session=eyJ1c2VyX2lkIjoxMDAzMn0... 爆破 SECRET_KEY，成功则伪造 user_id；来源：recon_id_fuzz.id_fuzz_batch 建议；验收：找到 key 或字典穷尽后排除。"},{"id":"param_injection","text":"目标：对 /dashboard?username=、POST / username、POST /password/\u003cu\u003e password 测试 SSTI/SQLi/路径注入；来源：recon_crawl.crawl_result；验收：记录差异或排除。"},{"id":"hidden_endpoints","text":"目标：枚举常见隐藏路径（/flag、/admin、/debug、/console、/.env、/api 等）；来源：任务 vuln_test；验收：记录非 404 路径。"}],"current":"session_unsign"}}
```

