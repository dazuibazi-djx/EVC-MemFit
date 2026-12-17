# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"close_exploit_todos","todo_delta":{"close":[{"id":"order-archive-idor","outcome":"resolved","reason":"归档自己的 300123 后果显示在 /orders_archive（keyword 命中）；扫描 300100-300299 发现隐藏订单 300198 可被归档（200），归档后 GET /order/300198/receipt 返回 200 与 flag，side_effect_confirmed == true；记录为 ev-exploit-effect 与 ev-flag。","refs":["ev-exploit-effect","ev-flag"]},{"id":"side-effect-confirm","outcome":"resolved","reason":"利用链：越权归档 300198 -\u003e 成为 archiver -\u003e 读取收据得到 flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}，操作请求与后果响应均为一手报文；已上报 cybersecurity-risk (HIGH)。","refs":["ev-exploit-effect","ev-flag"]}]}}
```

