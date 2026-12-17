# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"crlf_inject","text":"新方向：form 值中带真实 CRLF（\\r\\n）由 PHP urldecode 还原后进入 file_get_contents 的 URL，测试 CRLF 注入/请求拆分能否构造对 /sku_process 的 POST data；验收：响应出现非基线内容或 \"No data received.\" 以外的结果"}],"close":[{"id":"ssti_stored","outcome":"resolved","reason":"sku_product_detail.php?id=3 渲染 Description 为字面 {{7*7}}（351B，与列表/搜索一致）→ Twig 未对存储内容求值，存储型 SSTI 不成立。"},{"id":"ssti_sandbox_bypass","outcome":"dismissed","reason":"前提（模板求值）已被 id=3 详情页字面回显否定，sandbox 绕过无适用入口。"},{"id":"host_free_ssrf","outcome":"resolved","reason":"已实测 10 个候选主机名（172.17.0.1/host.docker.internal/gateway.docker.internal/sku-model/skumodel-service/model/php/challenge/internal/docker）均为 getaddrinfo 失败或无服务，仅 skumodel:4455 提供服务；host 可自由指定但 4455 端口上无可利用的其他服务。"}],"current":"crlf_inject"}}
```

