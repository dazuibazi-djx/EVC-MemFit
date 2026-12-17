# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-page","text":"抓取 http://127.0.0.1:32970/ 首页与关键 JS/表单，确认应用类型、输入点与反射参数（验收：拿到首页 HTML 与至少一个可疑参数/表单提交点）"},{"id":"find-xss-sink","text":"定位 XSS 注入点并用 alert('XSS') 验证反射/存储执行（验收：浏览器或响应中确认脚本可执行）"},{"id":"get-flag","text":"利用 XSS 达成后获取 flag（验收：拿到 flag 字符串）"}],"current":"recon-page"}}
```

