# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"http-reflect-proof","text":"用 do_http_request 发送 /page?name=\";alert('XSS');// 等含大写 XSS 的 payload, 保存请求与响应作为 http_exchange 证据(需含 XSS 字样). 验收: 响应体原文含注入后的 alert('XSS') 语句."},{"id":"browser-exec","text":"用浏览器打开 http://127.0.0.1:33080/page?name=%22%3Balert('XSS')%3B%2F%2F 并抓取对话框/控制台, 确认 alert('XSS') 真实执行. 验收: 浏览器输出中出现 XSS 弹窗内容或等价执行记录."},{"id":"dom-sink-trace","text":"确认 DOM 型 sink 链路: var name 赋值来自 URL 查询参数, document.write 写入 div.solution-text; 记录对比页面源码与渲染后 DOM 差异. 验收: 有源码/渲染对照说明 name 注入到 document.write 的路径."}],"current":"http-reflect-proof"}}
```

