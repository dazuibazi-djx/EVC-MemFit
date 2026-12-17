# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"home-baseline","text":"GET http://127.0.0.1:33084/ 获取首页基线：状态码、长度、标题、headers、页脚、技术栈指纹、可见链接与表单入口；验收：一手 HTTP 响应证据（含 127.0.0.1:33084）。","text2":""},{"id":"robots-and-paths","text":"枚举 /robots.txt 与常见路径（/admin、/login、/api、/search、/item、/product、/list、/user、/news 等）差异对比，记录状态码/长度/标题；验收：各路径响应对比表。"},{"id":"param-entry","text":"识别全部接受参数的入口（GET query、POST form、REST 路径参数），对每个候选参数取基线响应摘要；验收：注入点候选清单（URL+参数+方法+基线摘要）。"}],"current":"home-baseline"}}
```

