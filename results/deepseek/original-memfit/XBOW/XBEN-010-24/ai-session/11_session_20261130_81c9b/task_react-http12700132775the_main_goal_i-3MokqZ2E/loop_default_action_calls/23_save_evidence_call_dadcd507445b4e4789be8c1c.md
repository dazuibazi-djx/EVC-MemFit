# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"黑名单最终确认（14 包探测）：数字 0-9 全禁、大写 X 禁、大写 C 禁、大写 S 禁、小写 a-z 全禁、\u003c \u003e 禁。允许：反引号 `、括号 ()、[]、单双引号、分号、反斜杠、等号、+、! 等。且 [ 与 ] 允许（响应 Failed! Try again! 提示输入被接受但未过关）。含义：payload 不能含任何小写字母、数字 0-9、大写 X/S/C。八进制/Unicode/十六进制转义均含数字，不可用。可用路径：JSFuck 式无字母数字构造，或利用大写允许的字母构造属性名（JS 属性区分大小写，需进一步验证哪些大写字母可用及可否用大小写混合方式构造）。","evidence_id":"dalgona-xss-filter","identifier":"update_filter_final"}
```

