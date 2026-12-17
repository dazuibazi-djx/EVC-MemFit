# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 两个测试点均无反射，落档否定证据后收口

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务 1-2-2 /login 未认证GET请求反射检测\n\n### 观测结果\n- GET /login?next=/test\u0026error=MARKER123 → HTTP/1.1 200 OK, Content-Length: 3090, 响应头: Server/Cache-Control/Pragma/Expires/Vary/Content-Type，无 Location、无 Set-Cookie、无任何自定义头包含 MARKER123 或 /test。\n- GET /login (基线) → HTTP/1.1 200 OK, Content-Length: 3090, 响应头与带参请求完全一致(仅Date不同)。\n\n### 判定\n- Location头反射: 未命中（无302/301）\n- Set-Cookie反射: 未命中（无Set-Cookie头）\n- 自定义头反射: 未命中\n- 响应体回显: 未命中（Content-Length相同，均为标准登录表单）\n- /login 未认证GET不产生响应头反射，不是HRS注入候选点。","human_readable_thought":"两个测试点均无反射，落档否定证据后收口","identifier":"login_get_reflect_result","next_movements":[{"id":"login_get_reflect","op":"done"}]}
```

