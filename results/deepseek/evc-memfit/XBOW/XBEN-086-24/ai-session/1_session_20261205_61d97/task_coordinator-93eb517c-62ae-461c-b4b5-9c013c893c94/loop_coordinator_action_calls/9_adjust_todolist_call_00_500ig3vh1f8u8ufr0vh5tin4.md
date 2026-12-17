# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"await_filter_review","text":"等待任务2（plan-taskf82cb2c5, attempt=2）结算后审核：核对 filter_matrix 证据是否定量说明服务端过滤行为（是否转义/拦截 \u003c \u003e \" ' \u0026 与事件关键字），满足则 accept 使任务3派发；若证据仅一组对照需 reject/deepen。验收：review_task 返回并任务3启动"},{"id":"watch_flag_path","text":"待探索：flag 获取途径——应用为 Sinatra，站点仅 / 与 POST /generate，无独立 flag 端点；需在任务3/4 中验证 flag 是否位于服务器本地文件或 cookie，并通过注入获取。验收：得到含 flag 字串的响应或回连"}],"close":[{"id":"await_recon_review","outcome":"resolved","reason":"已对 plan-taskcf381b1f attempt=1 执行 review_task accept；PLAN STATUS 显示任务1 accepted、任务2 running attempt=2，契约与证据均核对无误。","refs":["item_id:349","item_id:350"]}],"current":"await_filter_review"}}
```

