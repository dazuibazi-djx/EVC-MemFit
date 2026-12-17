# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 根路径 HTML 解析结果\n\n**目标**: http://127.0.0.1:8080/\n**响应状态**: HTTP/1.1 200 OK (324 bytes)\n**Server**: Apache/2.4.54 (Debian), PHP/7.4.33\n\n### 表单端点\n- Action: `\"\"` (空字符串，表示提交到当前 URL `/`)\n- Method: `POST`\n- 参数: `name` (type=text, required)\n- 提交按钮文本: \"Submit\"\n- 页面提示: \"Check article availability. Type the name or model.\"\n\n### JS/API 线索\n- 无 `\u003cscript\u003e` 标签\n- 无内联 JavaScript\n- 无 HTML 注释中的路径信息\n\n### 结论\n文章搜索功能入口确认为 **POST /** ，参数名为 `name`。无其他隐藏 API 或 JS 动态加载端点。","identifier":"root_html_parse_result","next_movements":[{"id":"parse_root_html","op":"done"}]}
```

