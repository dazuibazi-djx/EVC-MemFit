# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t8","text":"扫描 300160-300660 与更大区间订单 ID, 判定回执接口是否缺少归属校验 (来源: 回执按ID返回内容; 验收: 找到不属于 test 的订单ID仍返回内容)"},{"id":"t9","text":"待探索: 探测 /flag /admin /console /static 目录遍历等非订单路径 (来源: flag 需求; 验收: 200 且含 flag 或敏感内容)"}],"close":[{"id":"t6","outcome":"dismissed","reason":"以 user_id=10032/10031/10033/10001/1 分别 POST /password/test 均返回 302 -\u003e /dashboard?username=test 且新会话 cookie 仍解出 {'user_id':10032}, 说明服务端按 username 查库签发会话、忽略表单 hidden user_id, 该参数不构成身份冒用入口。","refs":["374"]},{"id":"t5","outcome":"dismissed","reason":"/dashboard?username=admin/john/1/2 与 /orders?user_id=10031/10033/10001/1 响应体均为 1985/6476 字节且 Welcome 恒为 John Doe、订单表恒为 test 的 4 笔, 参数被忽略、无越权数据差异。","refs":["351","438"]},{"id":"t2","outcome":"resolved","reason":"simple_crawler 深度3爬取仅发现 /static/css/bootstrap.min.css, 无其它链接; /orders 页面 JS 明确暴露唯一动态接口 /order/\u003cid\u003e/receipt。接口面已梳理完成。","refs":["404","358"]}],"current":"t8"}}
```

