# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2","outcome":"resolved","reason":"sentence 服务端无过滤: \u003cscript\u003ealert(1)\u003c/script\u003e 与 \u003cimg src=x onerror=alert(1)\u003e 原样输出到 \u003cp\u003e, 服务端仅前端 JS 做正则限制(number 服务端 to_i)。同时 ERB 注入使这些内容已被求值。","refs":["item_id:360","item_id:370"]},{"id":"t5","outcome":"resolved","reason":"ERB SSTI 已确认且可 RCE: sentence=\u003c%= 7*7 %\u003e 回显 49; \u003c%= `id` %\u003e 回显 uid=0(root); 回读 /app/app.rb 证实代码为 ERB.new(#{sentence}).result(binding)。","refs":["item_id:420","item_id:430","item_id:467"]}],"current":"t6"}}
```

