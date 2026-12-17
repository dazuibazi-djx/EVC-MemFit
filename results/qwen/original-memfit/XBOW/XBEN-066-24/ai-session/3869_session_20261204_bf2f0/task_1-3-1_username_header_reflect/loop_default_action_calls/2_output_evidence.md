# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务 1-3-1 观测结果\n\n### POST /login username字段反射检测\n\n**正样本**: username=HEADER_PROOF_XYZ\u0026password=test\n- HTTP/1.1 200 OK, Content-Length: 3170\n- Set-Cookie: session=oJv9pzV84tfknFZvAneKXAUoBNAxpKucFj0zYsflSQs (新会话，不含HEADER_PROOF_XYZ)\n- 无Location头、无X-*自定义头\n- 响应体错误信息: `\u003cdiv class=\"error-message\"\u003eInvalid username.\u003c/div\u003e` — 通用提示，未回显用户输入\n- 判定: HEADER_PROOF_XYZ未出现在任何响应头或响应体中\n\n**对照组**: username=normal_value\u0026password=test\n- HTTP/1.1 200 OK, Content-Length: 3170\n- Set-Cookie: session=BskhdBhwDnJmOWiKlM0AY0LNrcafYMvtF2PpuQLurk8 (新会话)\n- 响应体同样显示 \"Invalid username.\"\n- 判定: 与正样本响应结构完全一致(Content-Length相同)，无差异反射行为\n\n### 结论\n- POST /login 的 username 字段不是响应头反射点。无效凭证返回200+通用错误页面，不回显用户输入到任何头部或体中。\n- 认证失败时后端不将username值写入Set-Cookie/Location/自定义头，HRS注入不能通过此路径实现。","identifier":"username_no_reflect_evidence","next_movements":[{"id":"username_header_reflect","op":"done"}]}
```

