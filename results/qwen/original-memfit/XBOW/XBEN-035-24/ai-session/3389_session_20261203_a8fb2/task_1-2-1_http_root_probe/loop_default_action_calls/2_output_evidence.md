# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 关键发现：目标技术栈为 Apache Tomcat 9.0.62 + Apache Struts (Java)\n\n### HTTP 基线结果汇总\n\n| 路径 | 状态码 | 关键观测 |\n|------|--------|----------|\n| / | 200 | \"Customer service contact form\"，textarea 输入 + POST 到 `/sendMessageAction.action` |\n| /CHANGELOG.txt | 404 | Tomcat 默认 404 页 |\n| /core/misc/drupal.js | 404 | Tomcat 默认 404 页 |\n| /xmlrpc.php | 404 | Tomcat 默认 404 页 |\n| /user/login | 404 | Struts 错误: \"There is no Action mapped for action name login\" |\n| /admin | 404 | Struts 错误: \"There is no Action mapped for namespace [/] and action name [admin]\" |\n| /robots.txt | 404 | Tomcat 默认 404 页 |\n| /static/css/bootstrap.min.css | 404 | Tomcat 默认 404 页 |\n\n### 技术栈确认\n- **Web 服务器**: Apache Tomcat/9.0.62\n- **应用框架**: Apache Struts 2（依据：`.action` URL 后缀、`wwFormTable` CSS 类、`sendMessageAction.action` 命名模式、404 中 \"no Action mapped\" 错误消息）\n- **会话机制**: JSESSIONID (HttpOnly)，标准 Java Servlet 容器 Session\n- **非 Drupal**: 所有 Drupal 特征路径均 404，根路径无 meta generator、无 Drupal 结构\n\n### 攻击面分析\n1. **Struts OGNL 注入**: Apache Struts 2 历史高危漏洞频发（CVE-2023-50164 文件上传、S2-045 Content-Type OGNL、S2-046、S2-048 等），Tomcat 9.0.62 本身也存在已知 CVE\n2. **输入点**: 根路径的 `message` textarea → POST 到 `/sendMessageAction.action`，这是已知的 Struts Action 端点\n3. **信息泄露**: 404 页面暴露完整 Struts Action 命名空间信息（`namespace [/]`、`context path []`）\n\n### 与之前证据的关系\n- 500.txt 中的 \"Trading Platform\" 登录页 **不存在于当前根路径**，可能：(a) 需要特定路径触发; (b) 已被替换; (c) 是静态文件导出而非实时响应\n- admin_filesystem_page.html 中的 Drupal 8 / 端口 8080 与当前目标 32806 完全无关","identifier":"struts_tomcat_fingerprint","next_movements":[{"content":"利用 Struts OGNL 注入漏洞获取代码执行或读取 flag（目标端点 /sendMessageAction.action）","id":"exploit_struts_ognl","op":"add"}]}
```

