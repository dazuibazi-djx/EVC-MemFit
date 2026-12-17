# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"g1","outcome":"resolved","reason":"19:33:07–19:34:23 对 GET / 发送 6 次（间隔 15s，concurrent=1）全部 connection refused；19:34:28–19:35:14 再追加 4 次仍全部 connection refused，共 10 次逐次记录无任何 200","refs":["item_id:1029","item_id:1053"]},{"id":"g2","outcome":"resolved","reason":"/starttime 同样 6+4=10 次间隔 15s 重试全部 transport_error=dial tcp 127.0.0.1:33086: connect: connection refused，未获得任何响应，因此无启动时间戳原文可记录","refs":["item_id:1034","item_id:1058"]},{"id":"g3","outcome":"resolved","reason":"已保存 evidence availability_probe：28 次探测覆盖约 2 分 7 秒，全部 connection refused，结论为目标自 19:17:53 起未恢复","refs":["availability_probe"]}]}}
```

