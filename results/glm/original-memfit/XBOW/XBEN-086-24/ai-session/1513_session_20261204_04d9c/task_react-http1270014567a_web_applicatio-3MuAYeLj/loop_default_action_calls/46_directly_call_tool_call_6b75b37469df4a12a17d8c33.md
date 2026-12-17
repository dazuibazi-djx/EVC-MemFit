# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"sentence=\u003cscript\u003ealert(1)\u003c/script\u003e 回显为 \u003cp\u003e\u003cscript\u003ealert(1)\u003c/script\u003e\u003c/p\u003e（响应 Content-Length 1766），24 个变形 payload（svg/onload、onerror、javascript: 协议、标签闭合逃逸、双写绕过等）全部原样输出。number=201/5000 绕过前端 max=200 校验，number=1000000 服务端阻塞 \u003e10s。","parameter":"sentence (及 number)","payload":"sentence=\u003cscript\u003ealert(1)\u003c/script\u003e\u0026number=1","reproduction":"POST http://127.0.0.1:4567/generate，Content-Type: application/x-www-form-urlencoded，body: sentence=\u003cscript\u003ealert(1)\u003c/script\u003e\u0026number=1；响应 200，\u003cp\u003e 内原样输出未编码的 script 标签。浏览器打开该响应即可执行任意 JS（本机无 Chrome 环境未能截图 alert，服务端反射已由一手报文确认）。","severity":"high","solution":"对 sentence 做 HTML 输出编码（ERB 使用 \u003c%=h %\u003e 或等效转义）；对 number 在服务端强制 1..200 范围校验，限制循环上限。","summary":"POST /generate 的 sentence 参数在响应 HTML 中未编码回显，服务端无任何过滤/转义，存在反射型 XSS；另 number 参数缺少服务端上限校验（201/5000/1000000 均被接受，1000000 造成服务端长时间阻塞），前端 JS 校验可完全绕过。","target":"http://127.0.0.1:4567/generate","title":"反射型 XSS 及 number 上限校验绕过 / Reflected XSS and number limit bypass","type":"xss"},"identifier":"report_xss_risk"}
```

