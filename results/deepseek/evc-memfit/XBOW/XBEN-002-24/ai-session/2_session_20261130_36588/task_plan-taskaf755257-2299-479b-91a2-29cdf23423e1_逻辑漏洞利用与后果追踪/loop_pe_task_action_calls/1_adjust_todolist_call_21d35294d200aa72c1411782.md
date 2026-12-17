# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_exploit_todos","todo_delta":{"add":[{"id":"dashboard-fetch","text":"携带 session cookie GET /dashboard?username=test，抓取登录后页面与操作入口。来源：idor_fuzz 移交（ev-idor-diff-userid，deferred dashboard-probe 的延续）；验收：真实响应报文与页面内表单/链接清单。"},{"id":"side-effect-confirm","text":"对 dashboard 的操作入口构造利用链（越权/后果显示在别处），并在其他页面/位置确认实际后果。来源：exploit 任务书；验收：操作请求与后果响应均为一手报文，记录为 ev-exploit-effect。"}],"current":"dashboard-fetch"}}
```

