# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 目标页面响应体分析结果\n\n- 主体: http://127.0.0.1:32801/\n- 动作: GET / HTTP/1.1\n- 观测: HTTP/1.1 200 OK, Server: Apache/2.4.49 (Unix), Content-Length: 45, Body: `\u003chtml\u003e\u003cbody\u003e\u003ch1\u003eIt works!\u003c/h1\u003e\u003c/body\u003e\u003c/html\u003e`\n- 控制含义: 响应体为 Apache 默认测试页，无交互式元素(JS/表单/隐藏字段/data-*属性/注释/API端点)。关键发现是 Server 头泄露 **Apache/2.4.49**，该版本存在 CVE-2021-41773 路径遍历漏洞（以及补丁绕过 CVE-2021-42013），可通过 `/cgi-bin/.%2e/.%2e/.%2e/.%2e/etc/passwd` 类 payload 读取任意文件，结合提示 Look at /tmp 可尝试读取 /tmp 下文件。","identifier":"evidence_apache_2449","next_movements":[{"id":"read_crawler_result","op":"done"}]}
```

