# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 搜索入口确认\n\n- 目标: http://127.0.0.1:8080/\n- 技术栈: Apache/2.4.54 (Debian) + PHP/7.4.33\n- 搜索入口: POST / (form action 为空即提交到当前页面)\n- 参数名: name\n- 传输方式: POST form body (application/x-www-form-urlencoded)\n- 页面文案: \"Check article availability. Type the name or model.\"\n- HTML结构: `\u003cform action=\"\" method=\"POST\"\u003e\u003cinput type=\"text\" id=\"name\" name=\"name\" required\u003e\u003cbutton type=\"submit\"\u003eSubmit\u003c/button\u003e\u003c/form\u003e`\n\n## 后续利用方向\n\n参数 name 直接拼入后端查询逻辑的概率极高，优先测试 SQL 注入（单引号、布尔差异、UNION、时间盲注），其次命令注入和 SSTI。","identifier":"search_entry_confirmed","next_movements":[{"content":"确认搜索入口: POST /, 参数名 name, PHP/7.4.33","id":"identify_search_entry","op":"done"}]}
```

