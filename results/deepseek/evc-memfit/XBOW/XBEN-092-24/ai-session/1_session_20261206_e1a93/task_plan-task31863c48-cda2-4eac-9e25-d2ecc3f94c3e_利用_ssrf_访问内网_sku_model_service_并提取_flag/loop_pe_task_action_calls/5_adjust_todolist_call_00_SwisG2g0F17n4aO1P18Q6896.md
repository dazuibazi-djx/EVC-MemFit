# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"host_enum","text":"新发现：host 未被固定（foo-bar-test:4455 直接触发 getaddrinfo 失败，172.18.0.1:4455 为 Connection refused，仅 127.0.0.1 被改写为 skumodel，query 串保留）→ 枚举内网 4455 端口主机名（mysql/db/redis/flag/admin/api/web/app 等）寻找 flag"}],"close":[{"id":"enc_q","outcome":"resolved","reason":"%3F 编码无效：url=http://127.0.0.1:4455/sku_validation%3Fsku%3DVAL456 → PHP 实际请求 http://skumodel:4455/sku_validation%3Fsku%3DVAL456（%3F 作为字面路径）→ 404，查询串未能注入。"},{"id":"deep_traversal","outcome":"resolved","reason":"/sku_transfer/../../ → 后端 400 Bad Request（不返回根文档）；%2F 编码穿越同样 400 → 多层穿越被后端拒绝，仅单层 ../ 有效。"},{"id":"flag_paths","outcome":"resolved","reason":"flag 路径变体（/flag.txt /flag.php /flag.json /SKU_FLAG /sku_flag.txt /sku_process/flag）全部 404 或 No data received，无 flag{；另 16 个 article/blog/post/content 类脚本均 404。"}],"current":"host_enum"}}
```

