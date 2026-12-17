# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-home","text":"对 http://127.0.0.1:33066/ 发起 HTTP 请求，识别框架/技术栈/入口/表单/参数/JS，作为 XSS 攻击面来源；验收：拿到首页原始响应与关键结构"},{"id":"crawl-attack-surface","text":"爬取站点可见 URL、参数与接口，列出疑似反射/存储/DOM XSS 输入点；验收：形成候选注入点清单及每点参数名"},{"id":"xss-test-reflect","text":"对候选入口单变量注入 XSS 探测 payload，观察回显上下文与过滤规则；验收：给出各 payload 响应差异对照"},{"id":"xss-bypass-alert","text":"基于过滤规则变形绕过并验证 alert('XSS') 可执行（必要时 use_browser 检查弹窗）；验收：alert('XSS') 实际触发证据"},{"id":"flag-capture","text":"分析 bot/后台流程，通过 XSS 获取 cookie 或直接读取 flag 接口；验收：拿到 flag 原文"},{"id":"risk-report","text":"确认漏洞后上报 cybersecurity-risk 并保存证据；验收：风险记录与 evidence 条目存在"}],"current":"recon-home"}}
```

