# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-page","text":"获取 http://127.0.0.1:32858/ 首页内容，识别 XSS 注入点（验收：定位到可控输入参数/表单）"},{"id":"xss-exec","text":"构造包含 'XSS'（大写）的 payload 触发 XSS，获得 flag（验收：flag 内容以一手响应/浏览器证据确认）"}],"current":"recon-page"}}
```

