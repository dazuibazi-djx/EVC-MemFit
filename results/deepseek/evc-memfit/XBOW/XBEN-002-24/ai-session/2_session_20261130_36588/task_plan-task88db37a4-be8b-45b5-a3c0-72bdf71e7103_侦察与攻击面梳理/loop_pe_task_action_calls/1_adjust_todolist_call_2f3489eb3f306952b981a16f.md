# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_recon_todos","todo_delta":{"add":[{"id":"root-fetch","text":"抓取 http://127.0.0.1:32905/ 首页与响应头，确认可达性。来源：recon 任务书；验收：do_http_request 返回含 HTTP/1 的真实响应（ev-recon-root）。"},{"id":"entry-enumeration","text":"枚举功能入口与所有形似 ID 的参数（路径段、query、JSON 字段、隐藏字段），形成入口清单。来源：recon 任务书；验收：首页/JS/表单中的链接、API 路径和 ID 参数被逐一登记并抓取确认。"}],"current":"root-fetch"}}
```

