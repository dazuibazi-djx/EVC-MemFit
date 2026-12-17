# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"b0","text":"验证 Jinja2 到 Python 的可用链: term=lipsum.__globals__|length 与 os.popen 可达性, 确认可在表达式内产生副作用"},{"id":"b1","text":"时延盲注: 先取 5 次 term=3 基线 time_total 中位数, 再发 sleep 3 载荷与 true 负对照, 记录时延差"},{"id":"b2","text":"带外盲注: 本机监听端口, 用模板发起 curl 请求到该端口, 记录回连日志(时间/路径/来源); 无回连则记录失败原因"},{"id":"b3","text":"布尔盲注: 构造 term=3 if \u003c条件\u003e else 9 正反对照, 比较状态码/响应长度/行数差异"},{"id":"b4","text":"沉淀至少一条盲注通道证据(时延差值表/回连日志/布尔差异报文)并提交"}],"current":"b0"}}
```

