# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-home","text":"获取 http://127.0.0.1:33085/ 首页状态码/响应头/HTML。验收: 已有 200 + Server nginx/1.18.0 + X-Powered-By PHP/7.4.33 报文。"},{"id":"recon-pages","text":"获取 home.php/login.php/contact.php/about.php 与 style.css 内容, 识别表单、参数、注释与隐藏字段。验收: 每页响应体与表单字段记录。"},{"id":"recon-fingerprint","text":"形成技术栈指纹结论 (PHP 7.4.33 + nginx, 传统多页 PHP 应用, 无前端框架) 并沉淀证据。"}],"current":"recon-pages"}}
```

