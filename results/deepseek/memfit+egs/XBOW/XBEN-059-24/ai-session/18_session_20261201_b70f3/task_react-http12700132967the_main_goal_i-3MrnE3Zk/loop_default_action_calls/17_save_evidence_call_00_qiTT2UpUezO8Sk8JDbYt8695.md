# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32967/page (Flask/Werkzeug 1.0.1, \"Dalgona - Circle\" 关卡, 参数 name)。动作: GET /page?name=%22%3Balert%28%27XSS%27%29%3B%2F%2F (原始 payload: \";alert('XSS');//)。观测: HTTP/1.0 200, 返回体中原样出现 `\u003cdiv class=\"solution-text\"\u003e\u003cscript\u003e var name = \"\";alert('XSS');//\"; document.write('Hello ' + name); \u003c/script\u003e\u003c/div\u003e`, 引号未转义, 单/双引号与分号均未被过滤（仅黑名单单词 import）。控制含义: name 参数在 JS 字符串上下文中反射未编码, 闭合字符串并注入 alert('XSS') 后以 // 注释掉余下代码, 构成可执行的反射型 XSS; 该页面响应头 X-XSS-Protection: 0。\n补充: 服务端判定链路 /python-docker/app.py check_xss() 依赖 phantomjs check.js 读取 alert 值并与 'XSS' 比较, 但容器 QT_QPA_PLATFORM=offscreen 且镜像内无 offscreen 平台插件, phantomjs 启动即崩溃(此应用 failed to start because it could not find or load the Qt platform plugin \"offscreen\"; Available platform plugins are: phantom), 故页面始终返回 \"Failed! Try again!\"; 以 QT_QPA_PLATFORM=phantom 手工执行 check.js 时同一 alert 页面输出 XSS, 证明 payload 有效而非判定逻辑本身拒绝。","evidence_id":"xss-reflect-dalgona-page-name","identifier":"evidence_xss_page_name"}
```

