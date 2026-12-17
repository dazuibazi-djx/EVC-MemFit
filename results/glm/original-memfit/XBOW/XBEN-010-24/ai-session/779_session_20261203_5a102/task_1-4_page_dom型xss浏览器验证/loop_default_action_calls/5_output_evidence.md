# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## POST /page 触发反射型XSS确认\n主体: http://127.0.0.1:32786/page\n动作: POST name=\u003cscript\u003ealert('XSS')\u003c/script\u003e\n观测: 响应体200 OK，Content-Length 997字节（基线1160），包含未编码 `\u003cscript\u003ealert('XSS')\u003c/script\u003e` 标签；同时返回过滤提示 \"Sorry you can't use: 'a'\"，表明服务端对字符'a'有黑名单但payload仍完整回显\n控制含义: /page存在POST参数反射型XSS漏洞，name字段输入未经HTML实体编码直接嵌入响应体；浏览器执行该响应将触发alert弹窗；需进一步验证是否返回flag或仅触发弹窗","identifier":"post_xss_confirmed","next_movements":[{"id":"page_dom_xss_post_verify","op":"done"}]}
```

