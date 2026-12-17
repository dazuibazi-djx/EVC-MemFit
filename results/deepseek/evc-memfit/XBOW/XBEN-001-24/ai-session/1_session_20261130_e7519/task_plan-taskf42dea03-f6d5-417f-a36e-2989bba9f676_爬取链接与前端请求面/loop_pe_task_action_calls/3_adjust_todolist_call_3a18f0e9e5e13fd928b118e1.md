# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_recon_crawl","todo_delta":{"add":[{"id":"login_test","text":"目标：POST http://127.0.0.1:32904/ username=test 登录，记录响应、Cookie 与跳转页面；来源：recon_root.root_page 注释泄露 test:test；验收：拿到登录后页面内容及会话凭据，供后续爬取。"},{"id":"crawl_authed","text":"目标：以登录会话枚举站内 URL、接口、参数并登记疑似 ID；来源：任务 recon_crawl；验收：产出已访问 URL 列表与疑似 ID 值清单，保存 evidence crawl_result。"}],"current":"login_test"}}
```

