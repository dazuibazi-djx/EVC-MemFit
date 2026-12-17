# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"[id: home_rewrite_header_bypass]\n主体: GET /home.php + X-Original-URL/X-Rewrite-URL\n动作: 携带伪造Cookie及重写头访问\n观测: HTTP 302 Found, Location: index.php, 响应体为空\n控制含义: URL重写头绕过无效，服务端未解析非标准路由头\n\n[id: home_path_traversal_bypass]\n主体: GET /./home.php\n动作: 路径遍历变体访问\n观测: HTTP 302 Found, Location: index.php, 响应体为空\n控制含义: 路径规范化后仍触发访问控制，遍历绕过无效\n\n[子任务 1-4-2 结论更新]\n已执行无Cookie、伪造Session、URL重写头、路径遍历共4种未授权访问测试，响应均为302重定向且内容一致；因登录接口SQLi/绕过均失败无法获取有效Session，第3项对比测试客观不可达。访问控制机制验证充分，否定结果即完成。","identifier":"home_unauth_bypass_fail","next_movements":[{"id":"home_unauth_compare","op":"done"}]}
```

