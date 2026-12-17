# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /page端点name参数反射型XSS确认\n\n- **主体**: GET /page?name=CANARY_PAGE\n- **动作**: batch_do_http_request 对6个常见参数发送CANARY_PAGE标记\n- **观测**:\n  - `/page?name=CANARY_PAGE` 返回200/927字节，响应体第24行原样反射 `CANARY_PAGE`（位于 `\u003cform\u003e` 标签内、`\u003cinput\u003e` 之后），无HTML编码\n  - `/page?id=CANARY_PAGE` 返回500 Internal Server Error（290字节），id参数触发服务端异常\n  - 其余4个参数(q/search/input/value)均返回200/926字节，响应体不含CANARY_PAGE\n  - Content-Type: text/html; charset=utf-8\n- **控制含义**: name参数是有效反射型XSS注入点，输入未经转义直接嵌入HTML body；下一步应使用use_browser验证含'XSS'的payload执行并提取flag","identifier":"page_name_reflect_xss","next_movements":[{"id":"page_canary_probe","op":"done"},{"content":"对/page?name=发送\u003cscript\u003ealert('XSS')\u003c/script\u003e等Payload，用use_browser验证弹窗并提取flag","id":"page_name_xss_verify","op":"add"}]}
```

