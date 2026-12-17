# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"sku_read_phar","text":"新发现：内网 4455 存在未文档化端点 /sku_read，返回 {\"status\":\"failure\",\"message\":\"Phar file not found.\"}（616B）；已测 20+ 查询参数名与路径段均不改变该消息，疑为固定路径 phar 读取，验收：用已存在的 .phar 路径（如 /usr/local/bin/composer.phar）验证参数是否生效"}],"close":[{"id":"crlf_inject","outcome":"dismissed","reason":"form 值中真实 CRLF 被应用 filter_var 拦截：url=http://skumodel:4455/sku_transfer\\r\\nX-Test: injected → 响应 \"Invalid URL\"（596B），而正常 URL 为 794B；CRLF 未进入 file_get_contents，请求拆分不可行。"}],"current":"sku_read_phar"}}
```

