# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"sku_read_phar","text":"待探索：/sku_read 返回 \"Phar file not found.\" 且忽略 query/路径段 —— 需确认固定 phar 路径、能否通过 /sku_process 上传 JPG 生成 phar，或利用 phar:// 反序列化读取"},{"id":"arbitrary_host_4455","text":"待探索：host 不受限（foo-bar-test:4455 报 404、172.18.0.1:4455 与 web:4455 报 Connection refused），仅 127.0.0.1/localhost 被改写为 skumodel —— 枚举内网其它 4455 主机/服务名"}],"close":[{"id":"query_via_encoded_q","outcome":"dismissed","reason":"无需再用 %3F 绕过：attempt 6 一手证据显示 query 串本就被保留（警告文本中出现 ?x=1），仅 127.0.0.1/localhost 会被改写为 skumodel，原假设前提不成立。"},{"id":"process_via_query","outcome":"dismissed","reason":"已实测多种 POST 转发形式（method=POST\u0026data、http_method、type、content、raw body packet）均无法让 /sku_process 收到 data，query 传递 data 也无效（仍 No data received）；GET 通道无法触发写接口。"}],"current":"sku_read_phar"}}
```

