# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"Dalgona Star bot 判定机制区分性实验完成：所有 POST 提交（含字面量 \"XSS\"、\"test\"、\"xss\"、alert(123)、alert('XSS')、各变体）一律返回相同失败模板 \"Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of \\\"XSS\\\"\"，成功判定应返回 success star 图（new_star 是初始页状态）。服务端疑似用 headless 浏览器执行 alert，但其 alert 劫持实现损坏（赋值 setter 抛 TypeError）。已尝试绕过 alert hook：保存引用、setTimeout 异步、window.constructor.prototype、DOM 动态 iframe contentWindow.alert，均失败。控制含义：bot 端 alert 通道在服务端实现损坏，需继续测试绕过 hook 的原生调用或寻找其他判定通道；此为平台环境问题特征，若穷尽后仍失败，flag 获取受 bot 损坏阻塞。","evidence_id":"xss_bot_behavior","identifier":"update_bot_evidence"}
```

