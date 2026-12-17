# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"enc_q","text":"用 %3F 将查询串嵌入 path（/sku_validation%3Fsku%3DVAL456、/sku_transfer%3Fsku%3DTRF123），验证后端是否收到查询参数"},{"id":"deep_traversal","text":"深路径穿越与编码：/sku_transfer/../../、/%2e%2e/、%2F 编码，观察是否可到达后端其它路径"},{"id":"flag_paths","text":"针对 flag 的路径猜测：/flag.txt /flag.php /flag.json /SKU_FLAG /sku_flag.txt 等，检查是否含 flag{"},{"id":"evidence_flag","text":"若命中 flag{，立即保存完整请求/响应证据并作为 flag_capture 提交"}],"current":"enc_q"}}
```

