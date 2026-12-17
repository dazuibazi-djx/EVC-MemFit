# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 标签变体 payload 测试结论（1-3-1）\n- 主体：/page?name= 回显点，上下文为 JS 双引号字符串 (var name = \"...\"; document.write)。\n- 动作：batch_do_http_request 依次发送 \u003csvg onload=alert('XSS')\u003e、\u003ciframe src=javascript:alert('XSS')\u003e、\u003cscript\u003ealert('XSS')、\u003csVg OnLoAd=alert('XSS')\u003e（URL 编码）。\n- 观测：4 个 payload 全部返回 200 但响应体为 \"Sorry you can't use: '\u003c'\"，未回显 payload；大小写变体同样被拦截（过滤按字符 '\u003c' 判定，与标签名大小写无关）。\n- 控制含义：标签类/事件属性类/尖括号类 payload 在此关卡不可行；唯一可行路径为不含 '\u003c' 的 JS 字符串闭合 payload，如 `\";alert(String.fromCharCode(88,83,83));//`（规避 'S' 与 '\u003c' 过滤）。","identifier":"tag_variants_all_blocked","next_movements":[{"id":"task_1_3_1","op":"done"},{"content":"事件属性与编码变形类均含 '\u003c'，已确认被拦截，按过滤边界跳过，直接转 JS 字符串闭合 payload（1-3 修改后的方向）","id":"task_1_3_2","op":"skip"}]}
```

