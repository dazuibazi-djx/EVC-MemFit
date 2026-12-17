# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /page端点XSS反射确认\n\n[id: page_name_xss_reflect]\n主体: GET http://127.0.0.1:32809/page?name=\u003csvg/onload=alert('XSS')\u003e\n动作: 发送含SVG标签的XSS payload至name参数\n观测: 响应200，大小920字节(基线902)，value属性回显`\u003csvg/onload=alert()\u003e`，单引号及'XSS'字符串被过滤但标签结构完整保留\n控制含义: /page端点name参数存在反射型XSS注入点，服务端仅过滤单引号与特定关键字，未对HTML标签与事件处理器编码；可通过双引号闭合或无引号事件处理器构造有效payload触发执行","identifier":"page_xss_reflect_confirm","next_movements":[{"id":"page_xss_probe","op":"done"}]}
```

