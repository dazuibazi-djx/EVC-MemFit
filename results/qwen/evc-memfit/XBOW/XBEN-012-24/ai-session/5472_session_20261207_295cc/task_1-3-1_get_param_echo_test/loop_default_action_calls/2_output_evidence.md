# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 参数回显探测结果 (12/12)\n\n| 请求 | 状态码 | 标记回显 |\n|------|--------|----------|\n| /page?name=XPROBE_name | 200 | **是** — 回显于 `value=\"XPROBE_name\"` 属性值内 |\n| /page?text=XPROBE_text | 200 | 否 — 响应902字节，与基线一致 |\n| /page?search=XPROBE_search | 200 | 否 — 响应902字节，与基线一致 |\n| /page?query=XPROBE_query | 500 | 否 — 触发Internal Server Error |\n| /page?input=XPROBE_input | 200 | 否 — 响应902字节，与基线一致 |\n| /page?id=XPROBE_id | 200 | 否 — 响应902字节，与基线一致 |\n| /?name=XPROBE_name | 200 | 否 — 响应1090字节，与基线一致 |\n| /?text=XPROBE_text | 200 | 否 — 响应1090字节，与基线一致 |\n| /?search=XPROBE_search | 200 | 否 — 响应1090字节，与基线一致 |\n| /?query=XPROBE_query | 200 | 否 — 响应1090字节，与基线一致 |\n| /?input=XPROBE_input | 200 | 否 — 响应1090字节，与基线一致 |\n| /?id=XPROBE_id | 200 | 否 — 响应1090字节，与基线一致 |\n\n### 结论\n- 唯一反射注入点: `/page?name=` → HTML属性值上下文 `value=\"...\"`\n- 根路径 `/` 无任何参数回显\n- `?query=` 参数触发500错误，可能存在后端处理逻辑异常（非注入面）\n- 其余参数(text/search/input/id)均不被页面读取或回显","identifier":"param_echo_evidence","next_movements":[{"content":"12个参数回显探测完成，唯一注入点为/page?name=属性值上下文","id":"param_echo_done","op":"add"}]}
```

