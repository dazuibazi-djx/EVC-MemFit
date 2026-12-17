# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## 合法 ISBN 基线提交结果\n- ISBN-13 基线：POST /addbook, body=xml=\u003cBook\u003e...\u003cISBN\u003e9780000000002\u003c/ISBN\u003e...\u003c/Book\u003e (application/x-www-form-urlencoded)，响应 HTTP/1.1 200 OK，响应体含 \"You have append this book successfully !\" 且 Result 回显完整 Book XML（ISBN=9780000000002）。证据文件：/home/djx/yakit-projects/temp/http-request-599181963.txt / http-response-29704542.txt。\n- ISBN-10 基线：同模板提交 \u003cISBN\u003e0306406152\u003c/ISBN\u003e，响应 HTTP/1.1 200 OK，同样返回成功提示与完整 XML 回显。证据文件：/home/djx/yakit-projects/temp/http-request-1116283966.txt / http-response-4013802550.txt。\n- 控制含义：两条合法基线均成功且服务端直接回显解析后的 XML——后端对 XML 做服务端解析并原样回显，无可见校验拦截，为 1-2-2 非法 ISBN 对照与 1-3 注入/XXE 探测建立了基线。","identifier":"isbn_baseline_done","next_movements":[{"content":"ISBN-13 合法基线提交成功（200 OK，append successfully）","id":"isbn_baseline_isbn13","op":"done"},{"content":"ISBN-10 合法基线提交成功（200 OK，append successfully）","id":"isbn_baseline_isbn10","op":"done"}]}
```

