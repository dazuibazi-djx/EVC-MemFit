# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t8","outcome":"resolved","reason":"扫描 300160-300399 与 300400-300660 共 501 个订单 ID: 仅 300214(949B)/300327(981B)/300481(913B) 为 test 已知订单, 300401 返回 803B 且正文含 flag{85c0d827-5e28-4577-be2b-319bdcbf872d}, 300400/300402 等相邻 ID 仅返回 755B 空模板。300401 未出现在 test 的 /orders 列表中却可读取回执内容, 证实回执接口缺少订单归属校验(水平越权)。","refs":["475","482","491"]},{"id":"t7","outcome":"resolved","reason":"IDOR 已用一手数据确认: 以 test 会话 GET /order/300401/receipt 返回 200/803B 并包含 flag, 而该订单不属于 test; 对照相邻 ID 与不在列表的 300122/300124 等均返回 755B 空模板。","refs":["475","482","491"]},{"id":"t3","outcome":"resolved","reason":"对所有形似 ID 的参数完成 fuzz: user_id(10031/10033/10001/1)、username(admin/john/1/2)、订单 ID(300100-300660)均已枚举; 唯一有效越权点为 /order/\u003cid\u003e/receipt 订单 ID。","refs":["351","438","475"]},{"id":"t9","outcome":"dismissed","reason":"/flag、/flag.txt、/admin、/api、/console、/robots.txt、/.git/config、/static/../app.py 等 18 个路径均返回 404(207B), 站点无额外路由; flag 实际来源于订单回执越权而非静态路径。","refs":["463"]}],"current":"t4"}}
```

