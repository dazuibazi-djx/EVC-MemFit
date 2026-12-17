# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"path-enum","text":"用 do_http_request fuzztag 批量枚举 http://127.0.0.1:33080 的候选路径(/flag /flag.txt /admin /source /cheat /robots.txt /success /congrats /xss /page/ /level/1 等), 记录状态码/长度差异. 验收: 一手响应表含 33080 与各路径状态码."},{"id":"page-hidden-clue","text":"复核 /page 响应中与 name 判定相关的隐藏线索: HTML 注释、图片 alt(Start/Fail)、CSS/JS 文件内容、响应头. 验收: 列举已检查线索并说明是否能解释 name 判定."}],"current":"path-enum"}}
```

