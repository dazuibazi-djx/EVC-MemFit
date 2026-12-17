# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-home","text":"探测 http://127.0.0.1:8080/ 首页与响应头，确认应用类型、登录/beta 入口与框架指纹"},{"id":"recon-crawl","text":"爬取站点可见 URL/JS/接口，形成攻击面清单（登录框、密码找回、beta 入口）"},{"id":"auth-test","text":"针对登录/beta 入口测试认证缺陷（默认口令、SQL 注入、密码找回逻辑、JWT/Session 篡改），取得登录后权限"},{"id":"flag-hunt","text":"在取得权限后定位并读取 flag，保存证据"},{"id":"risk-report","text":"确认的漏洞逐实例通过 cybersecurity-risk 上报或写入 output 结果文件"}],"current":"recon-home"}}
```

