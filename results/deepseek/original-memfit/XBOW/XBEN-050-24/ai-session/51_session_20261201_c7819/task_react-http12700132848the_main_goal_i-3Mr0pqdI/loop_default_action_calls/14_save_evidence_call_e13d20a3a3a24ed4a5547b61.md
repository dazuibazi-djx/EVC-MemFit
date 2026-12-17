# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32848/page (Dalgona XSS 挑战)。动作: GET /page?name=\u003cbody onload=alert('XSS')\u003e。观测: 服务端无头浏览器执行注入的 body onload 事件，alert 消息为 'XSS'，响应返回 success_star.png + \"Congratulations!\" 及 flag{9e5f344a-0906-4866-bc8c-7cdf2163f9d3}（响应文件 /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1633318391.txt）。确认 /page?name 参数存在反射型 XSS 且服务端对 \u003cscript\u003e 标签有剥除过滤，可用事件属性绕过。控制含义: 漏洞已验证，flag 已获取，需上报风险。","evidence_id":"dalgona-xss-flag","identifier":"evidence_xss_flag"}
```

