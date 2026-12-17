# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /page 输入点分析结果\n\n- 参数: POST `solution` (form method=post, input name=solution)\n- 回显位置: `\u003cinput type=text name=solution ... value=\"{user_input}\"\u003e`，值被原样插入 HTML 属性中\n- 过滤情况: `\u003cscript\u003ealert(1)\u003c/script\u003e` 未做任何过滤/转义，原样回显在 value 属性内\n- 服务端: Werkzeug/1.0.1 Python/2.7.18\n- 注入上下文: HTML attribute 内 (value=\"...\")，需通过引号闭合逃逸\n\n## /page/ 路径结果\n\n- POST /page/ → HTTP 404 NOT FOUND\n- 该路径不存在，无输入点\n\n## 攻击向量判断\n\npayload 需闭合 value 属性并注入可执行 HTML: `\"\u003e\u003csvg onload=alert('XSS')\u003e`","identifier":"evidence_page_analysis","next_movements":[{"id":"exec_get_page_html","op":"done"},{"id":"exec_test_marker","op":"done"},{"id":"exec_test_script","op":"done"}],"server_name":"n/a"}
```

