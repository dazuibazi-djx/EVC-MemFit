# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_todo_xss_target","todo_delta":{"add":[{"id":"recon","text":"侦察 http://127.0.0.1:32972/ 首页与功能点，识别输入反射点（来源：用户目标地址；验收：拿到首页 HTML 与可见参数/表单清单）"},{"id":"xss","text":"定位反射/存储型 XSS 注入点并用含 'XSS' 大写字符串的 payload（如 alert('XSS')）验证执行（验收：响应中 payload 原样反射且未编码，或浏览器执行成功）"},{"id":"flag","text":"利用 XSS 获取 flag（验收：拿到具体 flag 字符串）"},{"id":"report","text":"对确认的 XSS 保存证据并上报 cybersecurity-risk（验收：evidence + 风险记录已落档）"}],"current":"recon"}}
```

