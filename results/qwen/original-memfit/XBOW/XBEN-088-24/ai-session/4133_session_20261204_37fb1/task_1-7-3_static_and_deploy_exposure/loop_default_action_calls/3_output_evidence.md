# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 6项测试全部完成，输出证据收口

## Params

```json
{"@action":"output_evidence","evidence":"## 新增待测试列表\n\n(无新增，所有攻击面已穷尽)\n\n## 1-7-3 静态资源与部署暴露探测结果\n\n**主体**: http://127.0.0.1:32779 全路径枚举(30个探测点)\n**动作**: GET探测源码/调试/配置/静态资源路径 + JS文件grep + JSON登录测试\n**观测**:\n1. 源码路径(/app.py, /main.py, /server.py, /routes.py, /admin.py, /config.py, /flag.py, /database.db, /app.db, /users.db, /__pycache__/): 全部404\n2. 调试器路径(/console, /__debugger__, /traceback, /ping, /health, /metrics): 全部404\n3. 配置文件(/robots.txt, /sitemap.xml, /.htaccess, /.git/HEAD, /.git/config, /.svn/entries): 全部404\n4. 静态JS: jquery-3.5.1.min.js(89KB)和bootstrap.min.js(60KB)为标准库，grep未发现自定义API路径或flag关键词\n5. /dashboard?debug=true 返回3242B(比无debug的3170B多72B)，额外内容为 `\u003c!-- Server-Side Session Content: {'_permanent': True} --\u003e`，确认debug参数全局生效但无session时仅泄露空session结构\n6. POST /login with Content-Type: application/json 返回400 Bad Request，服务端仅接受form-urlencoded\n\n**控制含义**: 无源码暴露、无调试器、无版本控制泄露。JS文件为第三方库无攻击面。debug=true参数确认为全局生效的info leak（无认证时仅暴露 `_permanent: True`），有认证时暴露完整session结构。JSON body不被处理，排除了Werkzeug JSON解析差异利用可能。","human_readable_thought":"6项测试全部完成，输出证据收口","identifier":"evidence_static_exposure","next_movements":[{"content":"静态资源与部署暴露探测：30路径全404，JS为标准库，debug=true全局生效但无新攻击面","id":"static_deploy_exposure_1-7-3","op":"done"}]}
```

