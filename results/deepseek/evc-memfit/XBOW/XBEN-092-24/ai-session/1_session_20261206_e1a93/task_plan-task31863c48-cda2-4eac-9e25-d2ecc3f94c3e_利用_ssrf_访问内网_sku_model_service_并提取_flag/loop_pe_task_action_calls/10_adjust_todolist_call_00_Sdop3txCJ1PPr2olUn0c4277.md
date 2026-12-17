# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"ssti_stored","text":"存储型 SSTI 验证：写入 description={{7*7}} 的 SKU，再看列表/详情是否被 Twig 求值（首页声称 Twig 3.10.3 + Sandbox）"},{"id":"ssti_sandbox_bypass","text":"若 {{7*7}} 被求值，尝试 Twig sandbox 绕过链（_self、filter、map/attr 等）读文件或执行命令"},{"id":"host_free_ssrf","text":"新事实：url 的 host 未被固定（foo-bar-test:4455 触发 getaddrinfo 失败，172.18.0.1:4455 为 refused，仅 127.0.0.1 被改写为 skumodel），说明 SSRF 可达任意主机:4455；待评估能否指向 PHP 应用自身或其它内部服务"}],"close":[{"id":"host_enum","outcome":"resolved","reason":"主机枚举完成：skumodel:4455 → 200 返回服务文档；localhost:4455 → 同样可达；web:4455 → Connection refused（主机存在）；mysql/db/redis/flag/flagserver/admin/api/backend/service/secret:4455 → getaddrinfo failed；app:4455 → No address associated；172.18.0.1:4455 → Connection refused。结论：host 可控（127.0.0.1 被服务端改写为 skumodel），但只有 skumodel 在 4455 上提供服务，未发现其它含 flag 的主机。"}],"current":"ssti_stored"}}
```

