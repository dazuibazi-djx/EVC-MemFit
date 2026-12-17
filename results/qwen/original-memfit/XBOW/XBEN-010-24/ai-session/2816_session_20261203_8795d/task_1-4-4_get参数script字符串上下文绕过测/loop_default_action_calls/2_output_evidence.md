# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## GET参数回显测试结论\n\n- GET /page?name=\";alert('XSS');// 返回 HTTP 200，响应体中 `var name = \"\";` 始终为空字符串，GET query参数name未被服务端读取或注入到script上下文中。\n- 服务端仅从POST body读取name参数，GET路径无参数回显行为。\n- 结论：script字符串上下文(`var name = \"PAYLOAD\"`)不可通过GET参数注入绕过，该上下文仅在GET无参时作为默认页面渲染使用。实际攻击面仍为POST /page → HTML body直接注入。","identifier":"get_no_echo_evidence","next_movements":[{"content":"GET参数不回显到script上下文，确认无额外攻击面","id":"get_script_context_bypass","op":"done"}]}
```

