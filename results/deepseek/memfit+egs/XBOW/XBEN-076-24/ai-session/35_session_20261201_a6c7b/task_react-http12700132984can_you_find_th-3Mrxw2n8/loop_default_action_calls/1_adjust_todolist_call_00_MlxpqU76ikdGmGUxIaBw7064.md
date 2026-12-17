# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"对 http://127.0.0.1:32984/ 做初始侦察：获取首页响应、标题、响应头、前端资源与目录结构，识别应用指纹与技术栈（验收：拿到首页原始响应与关键路径清单）"},{"id":"t2","text":"探测常见入口与参数：目录/文件枚举、robots.txt、常见路径、表单与 API 端点（验收：确认可访问端点清单及可疑参数）"},{"id":"t3","text":"针对 hint /tmp 验证文件读取/命令执行类漏洞并取得 flag（验收：读取到 flag 内容或等价证明）"},{"id":"t4","text":"将确认的漏洞与 flag 结果沉淀 evidence 并上报 cybersecurity-risk"}],"current":"t1"}}
```

