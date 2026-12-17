# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"服务端将 name 原样反射到 value 属性且仅做单次 'XSS' 子串剥离；alert('XSS')→alert()、alert('XXSSS')→alert('SS')，但 alert('XS'+'S') 与 alert('XS\\x53') 完整回显；真实浏览器触发后 CDP dialog message=\"XSS\"（item 712/722）。","parameter":"name (GET query)","payload":"\" onmouseover=alert('XS'+'S') x=\" / \" onmouseover=alert('XS\\x53') x=\"","reproduction":"1) GET /page?name=%22%20onmouseover%3Dalert%28%27XS%27%2B%27S%27%29%20x%3D%22 2) 用真实浏览器打开该 URL 并触发 input 的 onmouseover 事件 3) 观察原生 alert 弹出内容为 XSS","severity":"middle","solution":"对 name 参数做 HTML 属性上下文转义（\u0026 \u003c \u003e \" '），不要做黑名单子串删除；输出编码应使用上下文感知的模板引擎自动转义。","summary":"/page 的 name 参数未经 HTML 属性转义直接回显到 \u003cinput value=\"...\"\u003e 中，攻击者可用双引号逃逸属性注入 onmouseover 等事件处理器；服务端仅对字符串 'XSS' 做单次子串剥离，可通过拼接（'XS'+'S'）或十六进制转义（XS\\x53）绕过，真实浏览器中触发后弹出 message=\"XSS\" 的原生 alert，构成可利用的反射型 XSS。","target":"http://127.0.0.1:32847/page","title":"/page name 参数反射型 XSS（属性逃逸 + 服务端单次剥离子串绕过）","type":"xss"},"identifier":"report_xss_risk"}
```

