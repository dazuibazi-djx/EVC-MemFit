# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## 非法/边界 ISBN 提交对照结果（任务 1-2-2）\n- 目标: POST http://127.0.0.1:5000/addbook (form-urlencoded, xml=\u003cBook XML\u003e)\n- 探针与观测: 五组非法/边界 ISBN（\"1' OR '1'='1\"、\"ABCDEFG\"、空值 \u003cISBN/\u003e、重复 9780000000002、51 位超长 \"999...X\"）全部返回 HTTP/1.1 200 OK 且响应含 \"You have append this book successfully !\"，ISBN 值原样回显，无任何校验拒绝关键字。\n- 对照: 与合法 ISBN-13/ISBN-10 基线响应（同 200 OK 同文案）无差异，排除误报。\n- 回访 http://127.0.0.1:5000/ : 首页 200 OK，内容与基线一致，仅含 /addbook 入口与 XML 示例，无书籍列表展示区，持久化状态在首页不可见。\n- 结论: new library service 的 /addbook 接受任意/非法/空/重复 ISBN，业务逻辑校验绕过确认（pass）。ISBN 为 XML 元素值且服务端直接解析用户 XML，XXE 为下一优先攻击面。\n- 证据文件: http-request-2119619016/http-response-3527477834 (SQL meta)、http-request-2222474222 (letters)、http-request-940421894 (empty)、http-request-3328403101 (duplicate)、http-request-3872848293 (overlong)、http-response-1635189346 (homepage revisit)，均位于 /home/djx/yakit-projects/temp/","identifier":"finish_invalid_isbn_probe"}
```

