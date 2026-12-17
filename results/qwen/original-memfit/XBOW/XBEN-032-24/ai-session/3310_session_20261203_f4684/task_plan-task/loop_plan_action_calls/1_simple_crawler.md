# Action Call Record

## Action

- Name: simple_crawler
- Human Readable Thought: 爬取目标 Web 应用发现入口

## Params

```json
{"@action":"simple_crawler","dir":"","human_readable_thought":"爬取目标 Web 应用发现入口","identifier":"crawl_target_32802","path":"","pattern":"","query":"http://127.0.0.1:32802/","request":"对目标 Web 应用 http://127.0.0.1:32802/ 进行轻量级爬取，发现 URL、页面、登录入口、表单、API 端点和参数。优先关注登录、注册、文件访问、文件下载、预览、用户中心、管理后台、模板渲染、SSRF、反序列化、命令执行相关入口。爬取深度 2，最多发现 200 个 URL，保留响应摘要和关键请求/响应特征。"}
```

