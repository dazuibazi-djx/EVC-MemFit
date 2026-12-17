# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 输出序列化方式确认结论

## Params

```json
{"@action":"output_evidence","evidence":"## 新增确认事实\n\n### 序列化方式确认为 JSON + base64\n\n- **主体**: bookmarks cookie\n- **动作**: 向 /list 发送 4 种 payload 对比响应\n- **观测**:\n  - `pickle.dumps([1,2,3])` base64 → 500 Internal Server Error (json.loads 无法解析二进制 pickle 数据)\n  - 随机字节 base64 → 500 Internal Server Error (同上)\n  - `json.dumps([{name:test,url:http://x}])` base64 → 200 OK，页面渲染出 \"test\" 和 \"http://x\" 两条书签\n  - 原始 `W10K` → 200 OK，空书签列表\n- **控制含义**: 服务端使用 `base64.b64decode() → json.loads()` 解析 bookmarks cookie。不是 pickle，不是 ast.literal_eval（否则 pickle 二进制数据不会统一触发 500）。\n\n### user cookie 非 Flask signed session\n\n- **主体**: user=96ad785063674bd9a4ad7ec5febdc48e\n- **观测**: 32 位纯十六进制字符串，无 Flask session 的 base64.signature 格式（如 `eyJ...`.AbCd...）\n- **控制含义**: 该 cookie 为应用层自定义会话标识（疑似 MD5 用户哈希），不携带序列化对象，非反序列化攻击面。\n\n### 反序列化攻击入口\n\n- **端点**: GET /list，Cookie: bookmarks=\u003cbase64\u003e\n- **渲染逻辑**: 页面直接将 JSON 数组中每个对象的 name 和 url 字段渲染到 HTML 中（`\u003ch5\u003etest\u003c/h5\u003e` + `\u003ca href=\"http://x\"\u003ehttp://x\u003c/a\u003e`）\n- **可能利用方向**: JSON 本身不可 RCE，但渲染环节可能存在 SSTI（Jinja2 模板注入），需下游子任务 1-3 验证","human_readable_thought":"输出序列化方式确认结论","identifier":"confirm_json_serialization","next_movements":[{"id":"cookie_ser_confirm","op":"done"}],"server_name":""}
```

