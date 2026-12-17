# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量请求四个php页面、style.css与/images/目录，获取完整响应做攻击面测绘

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量请求四个php页面、style.css与/images/目录，获取完整响应做攻击面测绘","identifier":"recon_fetch_pages_and_dirs","next_movements":[{"content":"读取爬虫日志确认2个pending URL归属并逐一请求","id":"recon_pending_urls","op":"add"},{"content":"对四个.php页面做表单字段/隐藏input/注释分析并提取/style.css线索","id":"recon_pages_forms","op":"add"},{"content":"枚举/images/目录确认除logo.png外是否有敏感文件","id":"recon_images_dir","op":"add"},{"content":"对四个.php页面测试未暴露查询参数并对照无参基线","id":"recon_param_fuzz","op":"add"}],"tool_require_payload":"batch_do_http_request"}
```

